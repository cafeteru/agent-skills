# Agent skills

Skills for AI coding assistants that work in any project. Each one is a folder in `skills/` with a `SKILL.md`.

| Skill | What it does |
| --- | --- |
| [session-review](skills/session-review/SKILL.md) | At the end of a session, proposes improvements to the project's skills and instruction files, and to itself. It edits nothing until you choose. |

## Install

Clone the repository, then copy the skills to the folder that your assistant reads:

| Assistant | Folder for all your projects |
| --- | --- |
| Claude Code | `~/.claude/skills/` |
| GitHub Copilot | `~/.copilot/skills/` or `~/.agents/skills/` |
| Google Antigravity | `~/.gemini/config/skills/` |

These are the documented folders as of December 2026. Only Claude Code has been tried.

Linux, macOS, Termux or Git Bash:

```sh
git clone https://github.com/cafeteru/agent-skills.git
mkdir -p ~/.claude/skills
cp -r agent-skills/skills/* ~/.claude/skills/
```

PowerShell:

```powershell
git clone https://github.com/cafeteru/agent-skills.git
New-Item -ItemType Directory -Force "$HOME\.claude\skills"
Copy-Item -Recurse -Force agent-skills\skills\* "$HOME\.claude\skills\"
```

To update, run `git pull` in the clone and copy again.

## Use

Ask for it at the end of a session, or run `/session-review` in Claude Code.

## License

[MIT](LICENSE)
