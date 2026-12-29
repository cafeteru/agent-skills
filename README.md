# Agent skills

Skills for AI coding assistants that work in any project. Each one is a folder in `skills/` with a `SKILL.md`.

| Skill | What it does |
| --- | --- |
| [agent-instructions-doctor](skills/agent-instructions-doctor/SKILL.md) | Audits the instructions and skills that a repository gives to assistants, and reports problems without editing. |
| [agent-task-brief](skills/agent-task-brief/SKILL.md) | Writes a self-contained brief to hand a task to another agent, with its scope, done criteria and stop conditions. |
| [controlled-load-testing](skills/controlled-load-testing/SKILL.md) | Prepares and runs load tests with an approved profile, a rate cap and stop conditions. |
| [gitlab-mr-creator](skills/gitlab-mr-creator/SKILL.md) | Opens a GitLab merge request with `glab`, after checking conflicts and the exact changes. |
| [service-contracts-and-migrations](skills/service-contracts-and-migrations/SKILL.md) | Guides changes to APIs, events and database schemas so that they do not break their consumers. |
| [session-review](skills/session-review/SKILL.md) | At the end of a session, proposes improvements to the project's skills and instruction files, and to itself. It edits nothing until you choose. |
| [skills-sync](skills/skills-sync/SKILL.md) | Installs, updates and checks the links to these skills on your machine. |
| [trivy-container-image-security](skills/trivy-container-image-security/SKILL.md) | Scans Dockerfiles and images with Trivy, fixes what it can and records the evidence. |

## Install

Clone the repository and run the sync script. It links each skill into the folder of the assistants that it finds:

| Assistant | Folder for all your projects |
| --- | --- |
| Claude Code | `~/.claude/skills/` |
| GitHub Copilot | `~/.copilot/skills/` or `~/.agents/skills/` |
| Google Antigravity | `~/.gemini/config/skills/` |

These are the documented folders as of December 2026.

Linux, macOS or Termux:

```sh
git clone https://github.com/cafeteru/agent-skills.git
sh agent-skills/skills/skills-sync/scripts/sync.sh --apply
```

Windows, in PowerShell:

```powershell
git clone https://github.com/cafeteru/agent-skills.git
pwsh -File agent-skills\skills\skills-sync\scripts\sync.ps1 -Apply
```

With Windows PowerShell, replace `pwsh` with `powershell -ExecutionPolicy Bypass`, which allows this one run.

The script does not touch a skill that you installed before by copying it: it reports it. To replace the copy with a link, run it again with `--replace <path>` (`-Replace <path>`). The copy moves to `~/.skills-sync-backup/`.

Keep the clone on `main` and do not move it. To update, ask your assistant to sync the skills, or run the script again with `--apply`.

If your assistant does not find a linked skill, copy the folder instead, and copy it again after each update.

## Use

The assistant loads a skill when the task matches its description. In Claude Code you can also run it by name, such as `/session-review`.

With `session-review`, lessons about a project stay in that project. Lessons about the skill itself come back here as pull requests, one per lesson, which you review and merge.

## Tests

Each skill has tests in `tests/`. CI runs them on Linux, macOS and Windows. The rules to add or change a skill are in [AGENTS.md](AGENTS.md).

## License

[MIT](LICENSE)
