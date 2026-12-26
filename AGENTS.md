# Instructions for this repository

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

On Windows, the `sh` test of `skills-sync` is skipped. CI runs all tests on Linux, macOS and Windows.
