---
name: skills-sync
description: Use when the user wants to install, update or check the skills or global instructions of the agent-skills repository on this machine, for example after merging a pull request there, or when a skill or rule is missing or out of date. Not for writing a new skill.
---

# Skills sync

Keep the skills of this machine linked to a local clone of `cafeteru/agent-skills`. A script in `scripts/`, next to this file, does the work. Do not repeat its steps by hand.

## 1. Check

Run the script without options. It changes nothing.

```sh
sh scripts/sync.sh
```

```powershell
pwsh -File scripts/sync.ps1
```

Use `sync.ps1` on Windows, also from Git Bash. In Windows PowerShell, use `powershell` in place of `pwsh`. If this folder is a copy and not a link, run the script of the clone, or give the clone with `--repo <path>` (`-Repo <path>`).

## 2. Apply

Show the user the result and what you intend to run.

| State | Meaning | Action |
| --- | --- | --- |
| `ok` | Linked to the clone | None |
| `missing` | Not installed | `--apply` (`-Apply`) links it |
| `copy-same` | Copy, equal to the clone | Ask, then `--replace <path>` (`-Replace <path>`) |
| `copy-differs` | Copy with other content | Show the differences first: they can be changes of the user |
| `other-link` | Link to another place | Say where it points, then ask |
| `stale` | Link to a skill that the clone no longer has | Ask, then replace: it removes the link |

- `--apply` pulls the clone and then links what is missing. It needs the clone on `main` with no changes. If the pull fails, it links the skills of the current version and ends with an error. In any failure, report why. Do not switch branches or discard changes to make it pass.
- `--replace` moves a copy to `~/.skills-sync-backup/`. Say where it is.
- By default the script uses the assistants that have a folder in the home directory. To choose, pass each skills folder with `--target` (`-Target`). Repeat `--target` or `--replace` for several paths; in PowerShell, separate them with commas. An assistant that reads two of these folders shows each skill twice: ask which one to keep.

## Global instructions

`instructions/global.md` of the clone holds rules for all projects. Add `--instructions` (`-Instructions`) only when the user wants those rules on this machine. It handles the global file of each assistant found in the home directory, also when you give `--target`.

The script writes only between the `agent-skills:start` and `agent-skills:end` lines. `missing` and `outdated` change with `--apply`. For `broken`, show the file and ask the user to fix the marker lines.

If the user has the session-start hook of the README, it runs `--apply` in each new session. Read its result in `~/.claude/skills-sync.log` when a skill is missing or out of date.

End with the states after the change. A new skill can need a new session to appear.
