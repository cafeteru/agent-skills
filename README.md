# Agent skills

Skills for AI coding assistants that work in any project. Each one is a folder in `skills/` with a `SKILL.md`.

| Skill | What it does |
| --- | --- |
| [session-review](skills/session-review/SKILL.md) | At the end of a session, proposes improvements to the project's skills and instruction files, and to itself. It edits nothing until you choose. |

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
ln -s "$PWD/agent-skills/skills/session-review" ~/.claude/skills/session-review
```

Windows, in PowerShell (`ln -s` in Git Bash may copy instead of linking):

```powershell
git clone https://github.com/cafeteru/agent-skills.git
New-Item -ItemType Directory -Force "$HOME\.claude\skills"
New-Item -ItemType Junction -Path "$HOME\.claude\skills\session-review" -Target "$PWD\agent-skills\skills\session-review"
```

Keep the clone on `main` and do not move it. To update, run `git pull` in it.

If your assistant does not find a linked skill, copy the folder instead, and copy it again after each update.

## Use

Ask for it at the end of a session, or run `/session-review` in Claude Code.

Lessons about a project stay in that project. Lessons about the skill itself come back here as pull requests, one per lesson, which you review and merge.

## License

[MIT](LICENSE)
