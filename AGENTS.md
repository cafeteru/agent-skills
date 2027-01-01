# Instructions for this repository

- This repository is public. Skills must work in any project: no company names, hosts, IPs, accounts or internal links.
- `instructions/global.md` is copied into the global instructions of each machine that opts in: keep it short and general, with no company names, hosts, accounts or internal links.
- When adapting a skill from another repository or a text by someone else, rewrite it in your own words and without its history, and ask the user to confirm that it can be published.
- Installed skills link to the main clone: keep it on `main` and make changes in a separate worktree, from the clone: `git worktree add --no-track -b <branch> ../agent-skills-worktrees/<name> origin/main`. Without `--no-track`, the branch tracks `main`.
- Add each new skill to the table in `README.md`.
- Every skill has tests in `tests/<skill-name>.test.sh`, and `.test.ps1` for its PowerShell scripts. A new skill or a change in one comes with its tests, in the same pull request.
- Test what a script does, in temporary folders. For a skill that is only text, test that the rules that protect the user are in it.
- Make a new test fail once, to see that it can.
- Run the tests before a commit:

```sh
for t in tests/*.test.sh; do sh "$t" || exit 1; done
```

```powershell
pwsh -File tests/skills-sync.test.ps1
```

On Windows, the `sh` test of `skills-sync` is skipped. CI runs all tests on Linux and Windows.
