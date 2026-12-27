// Command sanitize_logs replaces common personal data and secrets in local log text.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/netip"
	"os"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// fieldKinds lists the labeled fields to redact. When two names differ only in
// their separators, the first kind wins.
var fieldKinds = []struct {
	kind  string
	names string
}{
	{"SECRET", `authorization auth password passwd secret token api_key access_key
		credential connection_string cookie set_cookie access_token refresh_token
		id_token client_secret private_key user username`},
	{"PERSON", `name full_name first_name last_name given_name family_name surname
		customer_name passenger_name guest_name contact_name user_name nombre
		apellido apellidos pasajero titular`},
	{"CONTACT", `email e_mail correo phone mobile telephone telefono teléfono address
		direccion dirección postal_code zip_code email_address phone_number
		mobile_number`},
	{"IDENTIFIER", `dni nie passport document_number iban account_number card_number
		ip ip_address customer_id passenger_id booking_reference passport_number
		document_id id_number identity_number social_security_number ssn`},
	{"PRIVATE_HOST", `host hostname database_hostname server_hostname`},
}

// fieldNames maps every accepted spelling, in lower case, to its kind.
var fieldNames = buildFieldNames()

func buildFieldNames() map[string]string {
	byPlainName := map[string]string{}
	spellings := map[string]string{}
	for _, group := range fieldKinds {
		for _, name := range strings.Fields(group.names) {
			parts := strings.Split(name, "_")
			plain := strings.Join(parts, "")
			if _, ok := byPlainName[plain]; !ok {
				byPlainName[plain] = group.kind
			}
			variants := []string{parts[0]}
			for _, part := range parts[1:] {
				var next []string
				for _, variant := range variants {
					next = append(next, variant+part, variant+"_"+part, variant+"-"+part)
				}
				variants = next
			}
			for _, variant := range variants {
				spellings[variant] = byPlainName[plain]
			}
		}
	}
	return spellings
}

// secretSuffixes mark prefixed names, such as DB_PASSWORD or githubToken.
var secretSuffixes = []string{"password", "passwd", "secret", "token", "apikey",
	"accesskey", "secretkey", "privatekey", "credential", "credentials", "connectionstring"}

var separators = strings.NewReplacer("_", "", "-", "")

// kindOf returns the kind of a field name.
func kindOf(name string) (string, bool) {
	name = strings.ToLower(name)
	if kind, ok := fieldNames[name]; ok {
		return kind, true
	}
	// PWD alone is the working directory, so it needs a prefix and a separator.
	if strings.HasSuffix(name, "_pwd") || strings.HasSuffix(name, "-pwd") {
		return "SECRET", true
	}
	plain := separators.Replace(name)
	for _, suffix := range secretSuffixes {
		if strings.HasSuffix(plain, suffix) {
			return "SECRET", true
		}
	}
	return "", false
}

// pattern is a regular expression with context checks. Go has no lookbehind or
// lookahead, so code checks the preceding character, and a group separates the
// value from the character that follows it. Trying the expression only where a
// value can start is also much faster than searching the whole text.
type pattern struct {
	first  string          // ASCII characters that can start a value
	before func(rune) bool // characters that cannot precede a value
	re     *regexp.Regexp
}

// newPattern compiles core so that, unless after is empty, no character of that
// class follows it.
func newPattern(first string, before func(rune) bool, core, after string) pattern {
	if after != "" {
		after = `(?:[^` + after + `]|\z)`
	}
	return pattern{first, before, regexp.MustCompile(`\A(` + core + `)` + after)}
}

// replace calls redact for every value.
func (p pattern) replace(text string, redact func(string) string) string {
	var out strings.Builder
	copied := 0
	for i := 0; i < len(text); {
		if text[i] < utf8.RuneSelf && strings.IndexByte(p.first, text[i]) < 0 {
			i++
			continue
		}
		previous, size := utf8.DecodeLastRuneInString(text[:i])
		if size == 0 || !p.before(previous) {
			if match := p.re.FindStringSubmatchIndex(text[i:]); match != nil {
				out.WriteString(text[copied:i])
				out.WriteString(redact(text[i : i+match[3]]))
				i += match[3]
				copied = i
				continue
			}
		}
		_, size = utf8.DecodeRuneInString(text[i:])
		i += size
	}
	if copied == 0 {
		return text
	}
	out.WriteString(text[copied:])
	return out.String()
}

const (
	word    = `\pL\pN_`
	digit   = `\p{Nd}`
	digits  = "0123456789"
	letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
)

func isWord(r rune) bool { return r == '_' || unicode.IsLetter(r) || unicode.IsNumber(r) }

func isWordOr(others string) func(rune) bool {
	return func(r rune) bool { return isWord(r) || strings.ContainsRune(others, r) }
}

func isASCIIAlphanumeric(r rune) bool {
	return r < utf8.RuneSelf && r != '_' && isWord(r)
}

var bearer = newPattern("bB", isWord, `(?i:Bearer)[\s\pZ]+[A-Za-z0-9._~+/-]+=*`, "")

// linePatterns never match across lines. A line that has fewer than atLeast
// copies of needs cannot match, so it is skipped.
var linePatterns = []struct {
	kind    string
	needs   string
	atLeast int
	valid   func(string) bool
	pattern
}{
	{"CONTACT", "@", 1, nil, newPattern(letters+digits+"._%+-", isWordOr(".+-"),
		`(?i:[A-Z0-9._%+-]+@[A-Z0-9.-]+\.[A-Z]{2,})`, word+`.\-`)},
	{"IDENTIFIER", "", 0, nil, newPattern(letters, isASCIIAlphanumeric,
		`(?i:[A-Z]{2}`+digit+`{2}(?:[ -]?[A-Z0-9]){11,30})`, `A-Za-z0-9`)},
	{"IDENTIFIER", "", 0, nil, newPattern(digits+"xyzXYZ", isASCIIAlphanumeric,
		`(?i:`+digit+`{8}[A-Z]|[XYZ]`+digit+`{7}[A-Z])`, `A-Za-z0-9`)},
	{"IDENTIFIER", ".", 3, validIP, newPattern(digits, isWordOr("."),
		`(?:`+digit+`{1,3}\.){3}`+digit+`{1,3}`, word+`.`)},
	{"IDENTIFIER", ":", 2, validIP, newPattern(digits+"abcdefABCDEF:", isWordOr(":"),
		`(?i:(?:[A-F0-9]{0,4}:){2,7}[A-F0-9]{0,4})`, word+`:`)},
	{"CONTACT", "", 0, nil, newPattern(digits+"+(", isWord,
		`(?:\+`+digit+`{1,3}[ .-]?)?(?:(?:\(`+digit+`{2,3}\)|`+digit+`{2,3})[ .-]){2,3}`+digit+`{2,4}|\+`+digit+`{8,15}`, word)},
	{"IDENTIFIER", "", 0, validCard, newPattern(digits, unicode.IsDigit,
		`(?:`+digit+`[ -]?){13,19}`, digit)},
}

var secretPatterns = []struct {
	label   string
	needs   string
	atLeast int
	pattern
}{
	{jwtLabel, ".", 2, newPattern("e", isWordOr("-"),
		`eyJ[A-Za-z0-9_-]{7,}\.[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}`, word+`\-`)},
	{apiKeyLabel, "", 0, newPattern("sgA", isWord,
		`sk-[A-Za-z0-9_-]{15,}[A-Za-z0-9_]|gh[pousr]_[A-Za-z0-9]{20,}|AKIA[A-Z0-9]{16}`, word)},
}

// option matches a command-line option whose value follows a space.
var option = newPattern("-", isWordOr("-"),
	`--?[A-Za-z][A-Za-z0-9_-]*[ \t]+(?:"[^"\r\n]*"|'[^'\r\n]*'|[^\s"'-][^\s"']*)`, "")

// listOption matches an option and its value as two items of a list.
var listOption = newPattern(`"'`, func(rune) bool { return false },
	`["']--?[A-Za-z][A-Za-z0-9_-]*["'][ \t]*,[ \t]*(?:"(?:\\.|[^"\\\r\n])*"|'[^'\r\n]*')`, "")

// urlPassword matches scheme://user:password@, up to the last @ before the path.
var urlPassword = regexp.MustCompile(`(://[^/\s:@"'?#]*:)([^/\s"'?#]+)@`)

func validIP(value string) bool {
	_, err := netip.ParseAddr(value)
	return err == nil
}

// validCard applies the Luhn check.
func validCard(value string) bool {
	total, count := 0, 0
	for i := len(value) - 1; i >= 0; i-- {
		if value[i] < '0' || value[i] > '9' {
			continue
		}
		number := int(value[i] - '0')
		if count%2 == 1 {
			number *= 2
			if number > 9 {
				number -= 9
			}
		}
		total += number
		count++
	}
	return count >= 13 && count <= 19 && total%10 == 0
}

type tokenKey struct{ kind, value string }

// Sanitizer gives equal values the same token during one run.
type Sanitizer struct {
	tokens map[tokenKey]string
	counts map[string]int
	issued map[string]bool

	line     int // line of the value being replaced, for the report
	findings map[string]*finding
}

func newSanitizer() *Sanitizer {
	return &Sanitizer{tokens: map[tokenKey]string{}, counts: map[string]int{}, issued: map[string]bool{}, findings: map[string]*finding{}}
}

// token returns the token for a value. The label names it in the report.
func (s *Sanitizer) token(kind, value, label string) string {
	key := tokenKey{kind, strings.ToLower(value)}
	if _, ok := s.tokens[key]; !ok {
		s.counts[kind]++
		s.tokens[key] = fmt.Sprintf("[%s_%d]", kind, s.counts[kind])
		s.issued[s.tokens[key]] = true
	}
	if kind == "SECRET" && !placeholder.MatchString(value) && !isUserName(label) {
		s.record(label, s.tokens[key])
	}
	return s.tokens[key]
}

// placeholder matches values that stand for a secret but do not contain it.
var placeholder = regexp.MustCompile(`(?i)^(?:\*+|\[?redacted\]?|<[^<>]*>?|\$\{[^}]*\}?|null|nil|none|undefined|true|false|[|>][0-9+-]*)$`)

func isUserName(label string) bool {
	plain := separators.Replace(strings.ToLower(label[strings.LastIndexAny(label, "./")+1:]))
	return plain == "user" || plain == "username"
}

// finding is where the secrets with one name appear.
type finding struct {
	label  string
	tokens []string
	lines  []int
}

func (s *Sanitizer) record(label, token string) {
	found := s.findings[label]
	if found == nil {
		found = &finding{label: label}
		s.findings[label] = found
	}
	if !slices.Contains(found.tokens, token) {
		found.tokens = append(found.tokens, token)
	}
	found.lines = append(found.lines, s.line)
}

const (
	bearerLabel = "bearer token"
	urlLabel    = "password in a URL"
	jwtLabel    = "JWT"
	apiKeyLabel = "API key"
)

// cleanLabel protects the report: a name read from the text can itself contain
// personal data or control characters.
func cleanLabel(label string) string {
	switch label {
	case bearerLabel, urlLabel, jwtLabel, apiKeyLabel:
		return label
	}
	return newSanitizer().Sanitize(strings.Map(func(r rune) rune {
		if !unicode.IsPrint(r) {
			return ' '
		}
		return r
	}, label))
}

// report lists the secrets by name and line, never with their values.
func (s *Sanitizer) report(out io.Writer) {
	if len(s.findings) == 0 {
		fmt.Fprintln(out, "No secrets recognized. This does not prove that there are none.")
		return
	}
	var list []*finding
	for _, found := range s.findings {
		slices.Sort(found.lines)
		found.lines = slices.Compact(found.lines)
		list = append(list, found)
	}
	slices.SortFunc(list, func(a, b *finding) int {
		if a.lines[0] != b.lines[0] {
			return a.lines[0] - b.lines[0]
		}
		return strings.Compare(a.label, b.label)
	})
	fmt.Fprintln(out, "Possible secrets to review and change:")
	const most = 10
	for _, found := range list {
		label := cleanLabel(found.label)
		noun := "line"
		if len(found.lines) > 1 {
			noun = "lines"
		}
		var numbers []string
		for _, line := range found.lines[:min(most, len(found.lines))] {
			numbers = append(numbers, fmt.Sprint(line))
		}
		more := ""
		if extra := len(found.lines) - most; extra > 0 {
			more = fmt.Sprintf(" and %d more", extra)
		}
		tokens := strings.Join(found.tokens[:min(most, len(found.tokens))], " ")
		if len(found.tokens) > most {
			tokens += " ..."
		}
		fmt.Fprintf(out, "  %s: %s %s%s %s\n", label, noun, strings.Join(numbers, ", "), more, tokens)
	}
}

// Sanitize replaces labeled fields first, then values recognized by their format.
func (s *Sanitizer) Sanitize(text string) string {
	text = s.redactFields(s.redactYAML(s.redactJSON(strings.ToValidUTF8(text, "\uFFFD"), 1, false)))
	text = s.replaceLines(text, "-", 1, option, s.redactOption)
	text = s.replaceLines(text, "-", 1, listOption, s.redactListOption)
	text = s.redactURLs(text)
	for _, p := range linePatterns {
		text = s.replaceLines(text, p.needs, p.atLeast, p.pattern, func(value string) string {
			if p.valid != nil && !p.valid(value) {
				return value
			}
			return s.token(p.kind, value, "")
		})
	}
	rest, line := text, 1
	text = bearer.replace(text, func(value string) string {
		// Values arrive in order, so counting continues from the previous one.
		at := strings.Index(rest, value)
		scheme := len("Bearer")
		token := strings.TrimLeftFunc(value[scheme:], unicode.IsSpace)
		line += strings.Count(rest[:at+len(value)-len(token)], "\n")
		s.line = line
		rest = rest[at+len(value):]
		return value[:len(value)-len(token)] + s.token("SECRET", value, bearerLabel)
	})
	for _, p := range secretPatterns {
		text = s.replaceLines(text, p.needs, p.atLeast, p.pattern, func(value string) string {
			return s.token("SECRET", value, p.label)
		})
	}
	return text
}

func (s *Sanitizer) redactURLs(text string) string {
	var out strings.Builder
	copied, line := 0, 1
	for _, match := range urlPassword.FindAllStringSubmatchIndex(text, -1) {
		start, end := match[4], match[5]
		line += strings.Count(text[copied:start], "\n")
		s.line = line
		out.WriteString(text[copied:start])
		out.WriteString(s.token("SECRET", text[start:end], urlLabel))
		copied = end
	}
	out.WriteString(text[copied:])
	return out.String()
}

// redactOption replaces the value only for secrets: names such as --name are
// too common in commands that have no personal data.
func (s *Sanitizer) redactOption(text string) string {
	space := strings.IndexAny(text, " \t")
	if kind, _ := kindOf(strings.TrimLeft(text[:space], "-")); kind != "SECRET" {
		return text
	}
	rest := strings.TrimLeft(text[space:], " \t")
	quote, value := unquote(rest)
	if s.issued[value] {
		return text
	}
	return text[:len(text)-len(rest)] + quote + s.token("SECRET", value, strings.TrimLeft(text[:space], "-")) + quote
}

func (s *Sanitizer) redactListOption(text string) string {
	comma := strings.IndexByte(text, ',')
	name := strings.Trim(text[:comma], " \t\"'-")
	if kind, _ := kindOf(name); kind != "SECRET" {
		return text
	}
	rest := strings.TrimLeft(text[comma+1:], " \t")
	quote, value := unquote(rest)
	if s.issued[value] {
		return text
	}
	return text[:len(text)-len(rest)] + quote + s.token("SECRET", value, name) + quote
}

func (s *Sanitizer) replaceLines(text, needs string, atLeast int, p pattern, redact func(string) string) string {
	var out strings.Builder
	out.Grow(len(text))
	for s.line = 1; len(text) > 0; s.line++ {
		end := strings.IndexByte(text, '\n') + 1
		if end == 0 {
			end = len(text)
		}
		line := text[:end]
		text = text[end:]
		if atLeast == 0 || strings.Count(line, needs) >= atLeast {
			line = p.replace(line, redact)
		}
		out.WriteString(line)
	}
	return out.String()
}

// span is a JSON value to replace, as offsets in the text. When kind is empty,
// value is text that may contain more JSON.
type span struct {
	start, end         int
	kind, value, label string
}

// redactJSON reads each JSON object or array in the text, also inside strings.
// This finds what patterns cannot: values named by another member, and nested
// values. Line numbers start at line, and stay there when fixed is true.
func (s *Sanitizer) redactJSON(text string, line int, fixed bool) string {
	var out strings.Builder
	copied := 0
	for i := 0; i < len(text); i++ {
		inString := text[i] == '"' && i+1 < len(text) && (text[i+1] == '{' || text[i+1] == '[')
		if text[i] != '{' && text[i] != '[' && !inString {
			continue
		}
		document, ok := decodeJSON(text[i:])
		if !ok {
			continue
		}
		var spans []span
		findJSON(document, i, "", "", &spans)
		for _, found := range spans {
			end := min(found.end, len(text))
			if !fixed {
				line += strings.Count(text[copied:found.start], "\n")
			}
			out.WriteString(text[copied:found.start])
			copied = found.start
			s.line = line
			if found.kind != "" {
				out.WriteString(`"` + s.token(found.kind, strings.TrimSpace(found.value), found.label) + `"`)
				copied = end
			} else if inner := s.redactJSON(found.value, line, true); inner != found.value {
				out.WriteString(encodeString(inner))
				copied = end
			}
		}
		i = min(i+len(document), len(text)) - 1
	}
	out.WriteString(text[copied:])
	return out.String()
}

func encodeString(text string) string {
	var out strings.Builder
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	_ = encoder.Encode(text) // a string always encodes
	return strings.TrimSuffix(out.String(), "\n")
}

// decodeJSON returns the JSON value at the start of text. When the text ends too
// soon, it returns a completed copy, which can be longer than the text.
func decodeJSON(text string) (json.RawMessage, bool) {
	var document json.RawMessage
	err := json.NewDecoder(strings.NewReader(text)).Decode(&document)
	if err == nil {
		return document, true
	}
	if err != io.ErrUnexpectedEOF {
		return nil, false
	}
	var closers []byte
	quoted := false
	escape := len(text) // where an escape sequence that may be incomplete starts
	for i := 0; i < len(text); i++ {
		switch c := text[i]; {
		case quoted && c == '\\':
			escape = i
			i++
		case c == '"':
			quoted = !quoted
		case quoted:
		case c == '{':
			closers = append(closers, '}')
		case c == '[':
			closers = append(closers, ']')
		case (c == '}' || c == ']') && len(closers) > 0:
			closers = closers[:len(closers)-1]
		}
	}
	end := ""
	for i := len(closers) - 1; i >= 0; i-- {
		end += string(closers[i])
	}
	if quoted {
		for _, start := range []string{text, text[:escape]} {
			for _, middle := range []string{`"`, `":null`} {
				if candidate := start + middle + end; json.Valid([]byte(candidate)) {
					return json.RawMessage(candidate), true
				}
			}
		}
		return nil, false
	}
	partial := strings.TrimRight(text, "abcdefghijklmnopqrstuvwxyzE0123456789+-.")
	for _, start := range []string{text, partial} {
		for _, middle := range []string{"", "null", ":null", `"":null`} {
			if candidate := start + middle + end; json.Valid([]byte(candidate)) {
				return json.RawMessage(candidate), true
			}
		}
	}
	return nil, false
}

type member struct {
	key    string
	value  json.RawMessage
	offset int
}

// members lists the values of a valid object or array that starts at base.
func members(document json.RawMessage, base int) []member {
	decoder := json.NewDecoder(strings.NewReader(string(document)))
	decoder.UseNumber()
	opening, _ := decoder.Token()
	var list []member
	for decoder.More() {
		var next member
		if opening == json.Delim('{') {
			key, _ := decoder.Token()
			next.key, _ = key.(string)
		}
		if decoder.Decode(&next.value) != nil {
			break
		}
		next.offset = base + int(decoder.InputOffset()) - len(next.value)
		list = append(list, next)
	}
	return list
}

// findJSON collects the values to redact. A kind that is not empty applies to
// every string and number below, and label names them in the report.
func findJSON(value json.RawMessage, offset int, kind, label string, spans *[]span) {
	switch value[0] {
	case '{', '[':
	case 't', 'f', 'n':
		return
	default:
		if kind == "" && value[0] != '"' {
			return
		}
		content := string(value)
		if value[0] == '"' && json.Unmarshal(value, &content) != nil {
			return
		}
		if kind != "" && content != "" || strings.ContainsAny(content, "{[") {
			*spans = append(*spans, span{offset, offset + len(value), kind, content, label})
		}
		return
	}
	list := members(value, offset)
	// {"name": "DB_PASSWORD", "value": "..."} and {"kind": "Secret", "data": {}}.
	named, name, secret := "", "", false
	for _, item := range list {
		var content string
		if json.Unmarshal(item.value, &content) != nil {
			continue
		}
		switch strings.ToLower(item.key) {
		case "name", "key":
			if found, ok := kindOf(content[strings.LastIndexByte(content, '.')+1:]); ok {
				named, name = found, content
			}
		case "kind":
			secret = content == "Secret"
		}
	}
	for _, item := range list {
		itemKind, itemLabel := kind, strings.TrimPrefix(label+"/"+item.key, "/")
		if item.key == "" {
			itemLabel = label
		}
		if found, ok := kindOf(item.key[strings.LastIndexByte(item.key, '.')+1:]); ok && itemKind == "" {
			itemKind = found
		}
		if strings.EqualFold(item.key, "value") && named != "" {
			itemKind, itemLabel = named, name
		}
		if secret && (item.key == "data" || item.key == "stringData") {
			itemKind = "SECRET"
		}
		var content string
		if json.Unmarshal(item.value, &content) == nil && isNameOfSecret(item.key, content) {
			itemKind = kind
		}
		if itemKind == "" {
			itemLabel = "" // the path matters only below a sensitive name
		}
		findJSON(item.value, item.offset, itemKind, itemLabel, spans)
	}
}

var (
	yamlSecret = regexp.MustCompile(`^[ -]*kind: *["']?Secret["']?\s*$`)
	yamlMember = regexp.MustCompile(`^( *(?:- +)*)["']?([A-Za-z0-9_./-]+)["']? *:(?: +(.*?))?[ \t\r]*$`)
	yamlBlock  = regexp.MustCompile(`^[|>][0-9+-]*$`)
)

// redactYAML works by lines and indentation. It covers name and value pairs,
// block values and the data of a Kubernetes Secret.
func (s *Sanitizer) redactYAML(text string) string {
	lines := strings.SplitAfter(text, "\n")
	secretUntil := 0
	var block, data, pair struct {
		active      bool
		indent      int
		kind, label string
	}
	for i, full := range lines {
		s.line = i + 1
		if i >= secretUntil {
			// Each document is a Secret or not as a whole: kind can come last.
			data.active = false
			end, secret := i, false
			for ; end < len(lines) && (end == i || !strings.HasPrefix(lines[end], "---")); end++ {
				secret = secret || strings.Contains(lines[end], "Secret") && yamlSecret.MatchString(lines[end])
			}
			secretUntil = end
			data.kind = ""
			if secret {
				data.kind = "SECRET"
			}
		}
		line := strings.TrimRight(full, "\r\n")
		content := strings.TrimLeft(line, " ")
		if content == "" {
			continue
		}
		indent := len(line) - len(content)
		if block.active && indent > block.indent {
			lines[i] = full[:indent] + s.token(block.kind, strings.TrimSpace(content), block.label) + full[len(line):]
			continue
		}
		block.active = false
		if !strings.Contains(line, ": ") && !strings.HasSuffix(strings.TrimRight(line, " \t"), ":") {
			continue
		}
		match := yamlMember.FindStringSubmatchIndex(line)
		if match == nil {
			continue
		}
		indent = match[3]
		key, value, start := line[match[4]:match[5]], "", len(line)
		if match[6] >= 0 {
			start = match[6]
			value = line[start:match[7]]
		}
		if data.active && indent <= data.indent {
			data.active = false
		}
		if strings.Contains(line[:indent], "-") || indent != pair.indent {
			pair.active = false
		}
		kind, label := "", key
		plainKey := key[strings.LastIndexByte(key, '.')+1:]
		switch {
		case data.active:
			kind = "SECRET"
		case data.kind != "" && (key == "data" || key == "stringData"):
			if value == "" {
				data.active, data.indent = true, indent
				continue
			}
			kind = "SECRET"
		case strings.EqualFold(key, "value") && pair.active:
			kind, label = pair.kind, pair.label
		case strings.EqualFold(key, "name") || strings.EqualFold(key, "key"):
			name := strings.Trim(value, `"',`)
			if found, ok := kindOf(name[strings.LastIndexByte(name, '.')+1:]); ok {
				pair.active, pair.indent, pair.kind, pair.label = true, indent, found, name
			}
			continue
		}
		if yamlBlock.MatchString(value) {
			if kind == "" {
				kind, _ = kindOf(plainKey)
			}
			if kind != "" {
				block.active, block.indent, block.kind, block.label = true, indent, kind, label
			}
			continue
		}
		if kind == "" || value == "" {
			continue
		}
		comma := ""
		if strings.HasSuffix(value, `",`) {
			comma, value = ",", value[:len(value)-1]
		}
		quote, plain := unquote(value)
		if plain == "" || s.issued[plain] || s.redacted(plain) {
			continue
		}
		lines[i] = line[:start] + quote + s.token(kind, plain, label) + quote + comma + full[len(line):]
	}
	return strings.Join(lines, "")
}

// startsWithToken reports whether the whole value at the start of text is a token.
func (s *Sanitizer) startsWithToken(text string) bool {
	if text == "" || text[0] != '[' {
		return false
	}
	end := strings.IndexByte(text, ']') + 1
	return end > 0 && s.issued[text[:end]] && valueEnds(text, end)
}

// redacted reports whether text starts with a JSON object or array in which
// every string and number is already a token.
func (s *Sanitizer) redacted(text string) bool {
	if text == "" || text[0] != '{' && text[0] != '[' {
		return false
	}
	document, ok := decodeJSON(text)
	if !ok {
		return false
	}
	var leaves []span
	findJSON(document, 0, "SECRET", "", &leaves)
	for _, leaf := range leaves {
		if !s.issued[leaf.value] {
			return false
		}
	}
	return len(leaves) > 0
}

// redactFields replaces the value in name=value, name: value and "name": "value".
func (s *Sanitizer) redactFields(text string) string {
	var out strings.Builder
	out.Grow(len(text))
	pos, line := 0, 1
	for next := 0; next < len(text); {
		offset := strings.IndexAny(text[next:], ":=")
		if offset < 0 {
			break
		}
		separator := next + offset
		next = separator + 1
		name, kind, ok := fieldBefore(text, pos, separator)
		if !ok {
			continue
		}
		start, end, ok := valueAfter(text, separator+1)
		if !ok {
			continue
		}
		quote, value := unquote(text[start:end])
		if s.issued[value] {
			continue // already redacted as JSON
		}
		if s.redacted(text[start:]) || s.startsWithToken(text[start:]) {
			continue
		}
		if isResourceName(name, text[:separator], text[start:end]) {
			next = separator + 1
			continue
		}
		if isNameOfSecret(name, value) {
			continue // "name": "DB_PASSWORD" says which secret it is
		}
		line += strings.Count(text[pos:start], "\n")
		s.line = line
		out.WriteString(text[pos:start])
		out.WriteString(quote + s.token(kind, strings.TrimSpace(value), name) + quote)
		// Keep the line breaks, so that line numbers match the original.
		breaks := strings.Count(text[start:end], "\n")
		out.WriteString(strings.Repeat("\n", breaks))
		line += breaks
		pos, next = end, end
	}
	out.WriteString(text[pos:])
	return out.String()
}

// unquote separates a value from its quotes, which may be escaped, as in \"value\".
func unquote(text string) (quote, value string) {
	size := backslashes(text, 0) + 1
	if size <= len(text) && isQuote(text[size-1]) {
		quote = text[:size]
		if len(text) >= 2*size && strings.HasSuffix(text, quote) {
			return quote, text[size : len(text)-size]
		}
	}
	return "", text
}

// backslashes counts the consecutive backslashes from i.
func backslashes(text string, i int) int {
	return len(text[i:]) - len(strings.TrimLeft(text[i:], `\`))
}

// resourceTag matches the text before name= in an Android resource or manifest.
var resourceTag = regexp.MustCompile(`(?:<(?:string|plurals|string-array|integer-array|array|color|dimen|style|item|integer|bool|attr|declare-styleable|uses-permission|permission|uses-feature) +|android:)name$`)

var quotedName = regexp.MustCompile(`^"([A-Za-z0-9_.]+)"`)

// isResourceName reports whether name="..." names a resource and not a person.
// A resource that may hold a secret is still redacted, with its content.
func isResourceName(field, before, value string) bool {
	if field != "name" {
		return false
	}
	line := before[strings.LastIndexByte(before, '\n')+1:]
	match := quotedName.FindStringSubmatch(value)
	if match == nil || !resourceTag.MatchString(strings.TrimRight(line, " ")) {
		return false
	}
	resource := strings.ToLower(match[1])
	if _, ok := kindOf(resource[strings.LastIndexByte(resource, '.')+1:]); ok {
		return false
	}
	for _, word := range []string{"key", "pass", "pwd", "secret", "token", "credential"} {
		if strings.Contains(resource, word) {
			return false
		}
	}
	return true
}

var plainName = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)

// isNameOfSecret reports whether a field called name holds the name of a secret,
// as in an environment variable, and not the name of a person.
func isNameOfSecret(field, value string) bool {
	if !strings.EqualFold(field[strings.LastIndexByte(field, '.')+1:], "name") || !plainName.MatchString(value) {
		return false
	}
	kind, _ := kindOf(value[strings.LastIndexByte(value, '.')+1:])
	return kind == "SECRET"
}

// fieldBefore reads the field name that ends at separator, not going before limit.
func fieldBefore(text string, limit, separator int) (name, kind string, ok bool) {
	end := limit + len(strings.TrimRightFunc(text[limit:separator], unicode.IsSpace))
	// The quote includes its backslashes when the text is escaped JSON.
	quote := ""
	if end > limit && isQuote(text[end-1]) {
		before := strings.TrimRight(text[limit:end-1], `\`)
		quote = text[limit+len(before) : end]
		end = limit + len(before)
	}
	start := end
	for start > limit {
		r, size := utf8.DecodeLastRuneInString(text[:start])
		if !isKeyRune(r) {
			break
		}
		start -= size
	}
	if quote == "" {
		// Command-line options, such as --password=value.
		start += len(text[start:end]) - len(strings.TrimLeft(text[start:end], "-"))
	}
	name = text[start:end]
	segments := strings.Split(text[start:end], ".")
	last := len(segments) - 1
	kind, ok = kindOf(segments[last])
	if !ok {
		return "", "", false
	}
	for _, segment := range segments[:last] {
		if !isPlainName(segment) {
			return "", "", false
		}
	}
	if quote != "" {
		if !strings.HasSuffix(text[limit:start], quote) {
			return "", "", false
		}
		start -= len(quote)
	}
	if len(quote) > 1 || start > 0 && text[start-1] == '-' && quote == "" {
		return name, kind, true
	}
	before, size := utf8.DecodeLastRuneInString(text[:start])
	return name, kind, size == 0 || !isKeyRune(before)
}

// valueAfter finds the value that follows a separator.
func valueAfter(text string, from int) (start, end int, ok bool) {
	start = skipSpace(text, from)
	for {
		if end, ok = valueAt(text, start); ok {
			return start, end, true
		}
		if start == from {
			return 0, 0, false
		}
		_, size := utf8.DecodeLastRuneInString(text[:start])
		start -= size
	}
}

func valueAt(text string, start int) (int, bool) {
	if start < len(text) && isQuote(text[start]) {
		if end, ok := closingQuote(text, start); ok {
			return joinedEnd(text, end, otherQuote(text[start])), true
		}
	}
	if end, ok := closingEscapedQuote(text, start); ok {
		return end, true
	}
	const scheme = "bearer"
	if after := start + len(scheme); after < len(text) && strings.EqualFold(text[start:after], scheme) {
		if token := skipSpace(text, after); token > after {
			if end, ok := unquotedEnd(text, token); ok {
				return end, true
			}
		}
	}
	return unquotedEnd(text, start)
}

func closingQuote(text string, start int) (int, bool) {
	for i := start + 1; i < len(text); i++ {
		switch text[i] {
		case '\\':
			i++
			if i < len(text) && text[i] == '\n' {
				return 0, false
			}
		case text[start]:
			return i + 1, true
		}
	}
	return 0, false
}

// closingEscapedQuote finds the end of a value in escaped JSON, such as \"value\".
func closingEscapedQuote(text string, start int) (int, bool) {
	depth := backslashes(text, start)
	open := start + depth
	if depth == 0 || open == len(text) || !isQuote(text[open]) {
		return 0, false
	}
	for i := open + 1; i < len(text); i++ {
		count := backslashes(text, i)
		i += count
		if i == len(text) || text[i] != text[open] {
			continue
		}
		if count < depth {
			return 0, false // the text that contains the JSON ends here
		}
		// Quotes and backslashes inside the value have more backslashes.
		if count%(2*(depth+1)) == depth {
			return joinedEnd(text, i+1, `"'\`), true
		}
	}
	return 0, false
}

func otherQuote(quote byte) string {
	if quote == '"' {
		return "'"
	}
	return `"`
}

// joinedEnd extends a quoted value over text joined to its closing quote, unless
// that text can close something around the value. A repeated quote continues it.
func joinedEnd(text string, end int, closers string) int {
	next, size := utf8.DecodeRuneInString(text[end:])
	if size == 0 || unicode.IsSpace(next) || strings.ContainsRune(",;}])<&"+closers, next) {
		return end
	}
	end, _ = unquotedEnd(text, end)
	return end
}

// unquotedEnd extends a value of at least one character until something ends it.
func unquotedEnd(text string, start int) (int, bool) {
	if start >= len(text) || isTerminator(text[start]) {
		return 0, false
	}
	_, size := utf8.DecodeRuneInString(text[start:])
	for i := start + size; ; {
		if valueEnds(text, i) {
			return i, true
		}
		// Every position in one run of spaces gives the same answer.
		if after := skipInlineSpace(text, i); after > i {
			i = after
			continue
		}
		_, size = utf8.DecodeRuneInString(text[i:])
		i += size
	}
}

// valueEnds reports whether a terminator, the end of the text or another field starts at i.
func valueEnds(text string, i int) bool {
	if i >= len(text) || isTerminator(text[i]) {
		return true
	}
	name := skipSpace(text, i)
	if name == i || name == len(text) || !isNameStart(text[name]) {
		return false
	}
	for name < len(text) {
		r, size := utf8.DecodeRuneInString(text[name:])
		if !isKeyRune(r) {
			break
		}
		name += size
	}
	name = skipSpace(text, name)
	return name < len(text) && (text[name] == ':' || text[name] == '=')
}

func skipSpace(text string, i int) int {
	return len(text) - len(strings.TrimLeftFunc(text[i:], unicode.IsSpace))
}

func skipInlineSpace(text string, i int) int {
	return len(text) - len(strings.TrimLeftFunc(text[i:], func(r rune) bool {
		return r != '\r' && r != '\n' && unicode.IsSpace(r)
	}))
}

func isQuote(b byte) bool { return b == '"' || b == '\'' }

func isTerminator(b byte) bool { return strings.IndexByte(",;}]\r\n", b) >= 0 }

func isNameStart(b byte) bool {
	return b == '_' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z'
}

func isKeyRune(r rune) bool {
	return r == '.' || r == '-' || isWord(r)
}

func isPlainName(name string) bool {
	if name == "" || !isNameStart(name[0]) {
		return false
	}
	for i := 1; i < len(name); i++ {
		if b := name[i]; !isNameStart(b) && b != '-' && (b < '0' || b > '9') {
			return false
		}
	}
	return true
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) error {
	flags := flag.NewFlagSet("sanitize_logs", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() {
		fmt.Fprintln(stderr, "usage: sanitize_logs [--output FILE] [--report] [INPUT]\nReads standard input when INPUT is missing or -.")
		flags.PrintDefaults()
	}
	output := flags.String("output", "", "new sanitized file; refuses to overwrite an existing file")
	report := flags.Bool("report", false, "list the secrets found on standard error, by name and line, without values")
	// Accept --output before or after the input file.
	var inputs []string
	for {
		if err := flags.Parse(args); err != nil {
			return err
		}
		if flags.NArg() == 0 {
			break
		}
		inputs = append(inputs, flags.Arg(0))
		args = flags.Args()[1:]
	}
	if len(inputs) > 1 {
		return fmt.Errorf("expected one input file, got %d", len(inputs))
	}

	var raw []byte
	var err error
	if len(inputs) == 1 && inputs[0] != "-" {
		raw, err = os.ReadFile(inputs[0])
	} else {
		raw, err = io.ReadAll(stdin)
	}
	if err != nil {
		return err
	}
	sanitizer := newSanitizer()
	sanitized := sanitizer.Sanitize(string(raw))
	if *output != "" {
		file, err := os.OpenFile(*output, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if err != nil {
			return err
		}
		_, err = io.WriteString(file, sanitized)
		if closeErr := file.Close(); err == nil {
			err = closeErr
		}
		if err != nil {
			return err
		}
	} else if _, err := io.WriteString(stdout, sanitized); err != nil {
		return err
	}
	fmt.Fprintf(stderr, "Redacted unique values: %d. Pattern coverage is incomplete.\n", len(sanitizer.tokens))
	if *report {
		sanitizer.report(stderr)
	}
	return nil
}

func main() {
	switch err := run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr); err {
	case nil, flag.ErrHelp:
	default:
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(2)
	}
}
