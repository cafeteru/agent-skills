# Agent skills

Skills for AI coding assistants that work in any project. Each one is a folder in `skills/` with a `SKILL.md`.

| Skill | What it does |
| --- | --- |
| [controlled-load-testing](skills/controlled-load-testing/SKILL.md) | Prepares and runs load tests with an approved profile, a rate cap and stop conditions. |
| [local-log-sanitizer](skills/local-log-sanitizer/SKILL.md) | Replaces common personal data and secrets in logs before the assistant reads them, and lists which secrets to change. Needs Go 1.21 or later. |
| [session-review](skills/session-review/SKILL.md) | At the end of a session, proposes improvements to the project's skills and instruction files, and to itself. It edits nothing until you choose. |
| [trivy-container-image-security](skills/trivy-container-image-security/SKILL.md) | Scans Dockerfiles and images with Trivy, fixes what it can and records the evidence. |

## Install

Clone the repository, then link each skill into the folder that your assistant reads:

| Assistant | Folder for all your projects |
| --- | --- |
| Claude Code | `~/.claude/skills/` |
| GitHub Copilot | `~/.copilot/skills/` or `~/.agents/skills/` |
| Google Antigravity | `~/.gemini/config/skills/` |

These are the documented folders as of December 2026.

If you installed a skill before by copying it, delete that copy first.

Linux, macOS or Termux:

```sh
git clone https://github.com/cafeteru/agent-skills.git
mkdir -p ~/.claude/skills
for skill in "$PWD"/agent-skills/skills/*/; do
  ln -s "${skill%/}" ~/.claude/skills/
done
```

Windows, in PowerShell (`ln -s` in Git Bash may copy instead of linking):

```powershell
git clone https://github.com/cafeteru/agent-skills.git
New-Item -ItemType Directory -Force "$HOME\.claude\skills"
Get-ChildItem -Directory "$PWD\agent-skills\skills" | ForEach-Object {
  New-Item -ItemType Junction -Path "$HOME\.claude\skills\$($_.Name)" -Target $_.FullName
}
```

These commands link every skill. To install only some, link just those folders.

Keep the clone on `main` and do not move it. To update, run `git pull` in it, and link any new skill.

If your assistant does not find a linked skill, copy the folder instead, and copy it again after each update.

## Use

The assistant loads a skill when the task matches its description. In Claude Code you can also run it by name, such as `/session-review`.

With `session-review`, lessons about a project stay in that project. Lessons about the skill itself come back here as pull requests, one per lesson, which you review and merge.

## License

[MIT](LICENSE)
