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
	needs   string
	atLeast int
	pattern
}{
	{".", 2, newPattern(letters+digits+"_-", isWordOr("-"),
		`[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}`, word+`\-`)},
	{"", 0, newPattern("sgA", isWord,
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
}

func newSanitizer() *Sanitizer {
	return &Sanitizer{tokens: map[tokenKey]string{}, counts: map[string]int{}, issued: map[string]bool{}}
}

func (s *Sanitizer) token(kind, value string) string {
	key := tokenKey{kind, strings.ToLower(value)}
	if _, ok := s.tokens[key]; !ok {
		s.counts[kind]++
		s.tokens[key] = fmt.Sprintf("[%s_%d]", kind, s.counts[kind])
		s.issued[s.tokens[key]] = true
	}
	return s.tokens[key]
}

// Sanitize replaces labeled fields first, then values recognized by their format.
func (s *Sanitizer) Sanitize(text string) string {
	text = s.redactFields(s.redactJSON(strings.ToValidUTF8(text, "\uFFFD")))
	text = replaceLines(text, "-", 1, option, s.redactOption)
	text = replaceLines(text, "-", 1, listOption, s.redactListOption)
	text = urlPassword.ReplaceAllStringFunc(text, func(match string) string {
		parts := urlPassword.FindStringSubmatch(match)
		return parts[1] + s.token("SECRET", parts[2]) + "@"
	})
	for _, p := range linePatterns {
		text = replaceLines(text, p.needs, p.atLeast, p.pattern, func(value string) string {
			if p.valid != nil && !p.valid(value) {
				return value
			}
			return s.token(p.kind, value)
		})
	}
	text = bearer.replace(text, func(value string) string {
		scheme := len("Bearer")
		rest := strings.TrimLeftFunc(value[scheme:], unicode.IsSpace)
		return value[:len(value)-len(rest)] + s.token("SECRET", value)
	})
	for _, p := range secretPatterns {
		text = replaceLines(text, p.needs, p.atLeast, p.pattern, func(value string) string {
			return s.token("SECRET", value)
		})
	}
	return text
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
	return text[:len(text)-len(rest)] + quote + s.token("SECRET", value) + quote
}

func (s *Sanitizer) redactListOption(text string) string {
	comma := strings.IndexByte(text, ',')
	name := strings.Trim(text[:comma], " \t\"'-")
	if kind, _ := kindOf(name); kind != "SECRET" {
		return text
	}
	rest := strings.TrimLeft(text[comma+1:], " \t")
	quote, value := unquote(rest)
	return text[:len(text)-len(rest)] + quote + s.token("SECRET", value) + quote
}

func replaceLines(text, needs string, atLeast int, p pattern, redact func(string) string) string {
	var out strings.Builder
	out.Grow(len(text))
	for len(text) > 0 {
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

// span is a JSON value to replace, as offsets in the text.
type span struct {
	start, end  int
	kind, value string
}

// redactJSON reads each JSON object or array in the text. This finds what
// patterns cannot: values named by another member, and nested values.
func (s *Sanitizer) redactJSON(text string) string {
	var spans []span
	for i := 0; i < len(text); i++ {
		if text[i] != '{' && text[i] != '[' {
			continue
		}
		decoder := json.NewDecoder(strings.NewReader(text[i:]))
		var document json.RawMessage
		if decoder.Decode(&document) == nil {
			findJSON(document, i, "", &spans)
			i += int(decoder.InputOffset()) - 1
		}
	}
	var out strings.Builder
	copied := 0
	for _, found := range spans {
		out.WriteString(text[copied:found.start])
		out.WriteString(`"` + s.token(found.kind, strings.TrimSpace(found.value)) + `"`)
		copied = found.end
	}
	out.WriteString(text[copied:])
	return out.String()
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
// every string and number below.
func findJSON(value json.RawMessage, offset int, kind string, spans *[]span) {
	switch value[0] {
	case '{', '[':
	case 't', 'f', 'n':
		return
	default:
		if kind == "" {
			return
		}
		content := string(value)
		if value[0] == '"' && json.Unmarshal(value, &content) != nil {
			return
		}
		if content != "" {
			*spans = append(*spans, span{offset, offset + len(value), kind, content})
		}
		return
	}
	list := members(value, offset)
	// {"name": "DB_PASSWORD", "value": "..."} and {"kind": "Secret", "data": {}}.
	named, secret := "", false
	for _, item := range list {
		var content string
		if json.Unmarshal(item.value, &content) != nil {
			continue
		}
		switch strings.ToLower(item.key) {
		case "name", "key":
			if found, ok := kindOf(content[strings.LastIndexByte(content, '.')+1:]); ok {
				named = found
			}
		case "kind":
			secret = content == "Secret"
		}
	}
	for _, item := range list {
		itemKind := kind
		if found, ok := kindOf(item.key[strings.LastIndexByte(item.key, '.')+1:]); ok && itemKind == "" {
			itemKind = found
		}
		if strings.EqualFold(item.key, "value") && named != "" {
			itemKind = named
		}
		if secret && (item.key == "data" || item.key == "stringData") {
			itemKind = "SECRET"
		}
		findJSON(item.value, item.offset, itemKind, spans)
	}
}

// redacted reports whether text starts with a JSON object or array in which
// every string and number is already a token.
func (s *Sanitizer) redacted(text string) bool {
	if text == "" || text[0] != '{' && text[0] != '[' {
		return false
	}
	var document json.RawMessage
	if json.NewDecoder(strings.NewReader(text)).Decode(&document) != nil {
		return false
	}
	var leaves []span
	findJSON(document, 0, "SECRET", &leaves)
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
	pos := 0
	for next := 0; next < len(text); {
		offset := strings.IndexAny(text[next:], ":=")
		if offset < 0 {
			break
		}
		separator := next + offset
		next = separator + 1
		kind, ok := fieldBefore(text, pos, separator)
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
		if s.redacted(text[start:]) {
			continue
		}
		out.WriteString(text[pos:start])
		out.WriteString(quote + s.token(kind, strings.TrimSpace(value)) + quote)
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

// fieldBefore reads the field name that ends at separator, not going before limit.
func fieldBefore(text string, limit, separator int) (string, bool) {
	end := limit + len(strings.TrimRightFunc(text[limit:separator], unicode.IsSpace))
	// The quote includes its backslashes when the text is escaped JSON.
	quote := ""
	if end > limit && isQuote(text[end-1]) {
		name := strings.TrimRight(text[limit:end-1], `\`)
		quote = text[limit+len(name) : end]
		end = limit + len(name)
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
	segments := strings.Split(text[start:end], ".")
	last := len(segments) - 1
	kind, ok := kindOf(segments[last])
	if !ok {
		return "", false
	}
	for _, segment := range segments[:last] {
		if !isPlainName(segment) {
			return "", false
		}
	}
	if quote != "" {
		if !strings.HasSuffix(text[limit:start], quote) {
			return "", false
		}
		start -= len(quote)
	}
	if len(quote) > 1 || start > 0 && text[start-1] == '-' && quote == "" {
		return kind, true
	}
	before, size := utf8.DecodeLastRuneInString(text[:start])
	return kind, size == 0 || !isKeyRune(before)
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
		if end, ok := closingQuote(text, start); ok && valueEnds(text, end) {
			return end, true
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
			// Text joined to the quote is not valid JSON: treat it as part of the value.
			next, _ := utf8.DecodeRuneInString(text[i+1:])
			return i + 1, i+1 == len(text) || !isKeyRune(next)
		}
	}
	return 0, false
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
		fmt.Fprintln(stderr, "usage: sanitize_logs [--output FILE] [INPUT]\nReads standard input when INPUT is missing or -.")
		flags.PrintDefaults()
	}
	output := flags.String("output", "", "new sanitized file; refuses to overwrite an existing file")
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
