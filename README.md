# Agent skills

Skills for AI coding assistants that work in any project. Each one is a folder in `skills/` with a `SKILL.md`.

| Skill | What it does |
| --- | --- |
| [agent-instructions-doctor](skills/agent-instructions-doctor/SKILL.md) | Audits the instructions and skills that a repository gives to assistants, and reports problems without editing. |
| [agent-task-brief](skills/agent-task-brief/SKILL.md) | Writes a self-contained brief to hand a task to another agent, with its scope, done criteria and stop conditions. |
| [controlled-load-testing](skills/controlled-load-testing/SKILL.md) | Prepares and runs load tests with an approved profile, a rate cap and stop conditions. |
| [gitlab-mr-autofix](skills/gitlab-mr-autofix/SKILL.md) | Watches a GitLab merge request with `glab` and fixes pipeline failures, conflicts and review comments. |
| [gitlab-mr-creator](skills/gitlab-mr-creator/SKILL.md) | Opens a GitLab merge request with `glab`, after checking conflicts and the exact changes. |
| [graphify-code-navigation](skills/graphify-code-navigation/SKILL.md) | Finds callers, tests and the impact of a change with a local Graphify graph, kept fresh in each worktree. |
| [service-contracts-and-migrations](skills/service-contracts-and-migrations/SKILL.md) | Guides changes to APIs, events and database schemas so that they do not break their consumers. |
| [session-handoff](skills/session-handoff/SKILL.md) | Writes a one-page handoff of a long session, so that a new chat continues with a clean context, and resumes from it. |
| [session-review](skills/session-review/SKILL.md) | At the end of a session, proposes improvements to the project's skills and instruction files, and to itself. It edits nothing until you choose. |
| [skills-sync](skills/skills-sync/SKILL.md) | Installs, updates and checks the links to these skills, and the optional global instructions, on your machine. |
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

### Update at the start of each session

We recommend this, so that you always work with the latest version. In Claude Code, add a hook to `~/.claude/settings.json`, next to the settings that you already have. Change the path if your clone is not in your home folder:

```json
{
  "hooks": {
    "SessionStart": [
      {
        "matcher": "startup",
        "hooks": [
          {
            "type": "command",
            "command": "GIT_TERMINAL_PROMPT=0 GIT_SSH_COMMAND='ssh -o BatchMode=yes' sh \"$HOME/agent-skills/skills/skills-sync/scripts/sync.sh\" --apply > \"$HOME/.claude/skills-sync.log\" 2>&1 || true",
            "timeout": 10
          }
        ]
      }
    ]
  }
}
```

This is for Linux, macOS and Termux. On Windows, run `sync.ps1 -Apply` in the hook instead.

In GitHub Copilot CLI, add a file `skills-sync.json` to the folder of user hooks: `~/.copilot/hooks/`, or `%USERPROFILE%\.copilot\hooks\` on Windows. Copilot runs the `bash` command on Linux, macOS and Termux, and the `powershell` command on Windows:

```json
{
  "version": 1,
  "hooks": {
    "sessionStart": [
      {
        "type": "command",
        "bash": "sh \"$HOME/agent-skills/skills/skills-sync/scripts/sync.sh\" --apply > \"$HOME/.copilot/skills-sync.log\" 2>&1 || true",
        "powershell": "pwsh -NoProfile -File \"$HOME\\agent-skills\\skills\\skills-sync\\scripts\\sync.ps1\" -Apply *> \"$HOME\\.copilot\\skills-sync.log\"; exit 0",
        "env": { "GIT_TERMINAL_PROMPT": "0", "GIT_SSH_COMMAND": "ssh -o BatchMode=yes" },
        "timeoutSec": 10
      }
    ]
  }
}
```

With Windows PowerShell only, replace `pwsh -NoProfile` with `powershell -NoProfile -ExecutionPolicy Bypass`. If `COPILOT_HOME` is set, the folder is `$COPILOT_HOME/hooks/`. With the Copilot session sandbox on, the hook runs inside it and can lack access to the clone or to the skill folders.

- It uses no tokens: the assistant runs the script, and the output goes to `skills-sync.log` in its folder.
- It never asks for a password or to trust a host: an SSH key with a passphrase must be in your SSH agent.
- If the update fails, for example without network, the session starts with the version that you have. The log says why.
- A new skill can need one more session to appear.
- It installs what is merged in `main` without asking you. If you prefer to review the changes first, update by hand.

## Global instructions (optional)

[instructions/global.md](instructions/global.md) holds the rules that the author wants in all projects. Read it first. To add it to Claude Code, GitHub Copilot CLI and Google Antigravity, run the sync script with one more option:

```sh
sh agent-skills/skills/skills-sync/scripts/sync.sh --apply --instructions
```

```powershell
pwsh -File agent-skills\skills\skills-sync\scripts\sync.ps1 -Apply -Instructions
```

| Assistant | File |
| --- | --- |
| Claude Code | `~/.claude/CLAUDE.md` |
| GitHub Copilot CLI | `~/.copilot/copilot-instructions.md` |
| Google Antigravity | `~/.gemini/GEMINI.md` |

The script writes only between the `agent-skills:start` and `agent-skills:end` lines, and keeps the rest of the file. To keep the rules up to date, add the same option to the session-start hook. To remove them, delete those lines and what is between them, and remove the option.

## Use

The assistant loads a skill when the task matches its description. In Claude Code you can also run it by name, such as `/session-review`.

A project can have its own skill with the same name as one of these. In GitHub Copilot CLI, the project's skill then wins inside that repository; `copilot skill list` shows which one is active.

With `session-review`, lessons about a project stay in that project. Lessons about the skill itself come back here as pull requests, one per lesson, which you review and merge.

## Tests

Each skill has tests in `tests/`. CI runs them on Linux and Windows. The rules to add or change a skill are in [AGENTS.md](AGENTS.md).

## License

[MIT](LICENSE)
