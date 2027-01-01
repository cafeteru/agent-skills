---
name: session-review
description: Use at the end of a work session, when the user signs off, or when they ask which skills or instruction files to improve. Proposes changes to the project's skills, AGENTS.md, CLAUDE.md and docs from what the session taught, this skill included.
---

# Session review

Turn what this session taught into better instructions for the next one. The project's own instructions win on any conflict.

## 1. Collect the evidence

Go through the session, including any summary of its earlier part, and look for the signals below. If this session was already reviewed, cover only what happened since then.

- **Corrections:** the user changed the approach, repeated an instruction or rejected a result.
- **Wasted attempts:** a command, test or build failed for a reason that a note would have avoided.
- **Missing facts:** something had to be discovered that the instructions could have said.
- **Stale text:** the session changed behavior, commands, files or numbers that a document still describes the old way. Search the documents for the names of what changed.
- **Unused or ignored rules:** an instruction that was read and did not help, or was not followed because it is unclear.

Every proposal needs one concrete moment of the session behind it. If nothing qualifies, say so and stop: no change is a valid result.

## 2. Choose where it belongs

Find the instruction files that the project really has, then match:

| What was learned | Usual place |
| --- | --- |
| Rule for every task, architecture, Git workflow | `AGENTS.md`, `CLAUDE.md` or equivalent |
| How to do one kind of task | The matching project skill |
| How to do a task in any project | A personal or shared skill, not the project's |
| Command, path or trap of one machine | The environment or setup document |
| Background knowledge of the domain | The matching file in `docs/` |
| What the project does or how to build it, for people | `README.md` |
| How this review should work, in any project | This file |

- Read the target file first. Prefer correcting or deleting a line to adding one, and never state the same rule in two files.
- When one file imports or points to another, change the source, not the pointer.
- Propose a new file or skill only for a kind of task that will come back and fits no existing one.
- Leave out what the code, the tests or the Git history already say, and anything that only mattered today.
- Never include credentials or personal data, not even as an example.

## 3. Ask before editing

Answer in the user's language. Show at most five proposals, the most useful first. Group small fixes to the same file into one. If more qualify, say how many are left and show them on request. On a narrow screen, such as a phone terminal, use a short list instead of a table or a wide code block.

| # | File | Change | What happened in this session |
| --- | --- | --- | --- |

Give the exact text to add, replace or delete when it is short. Then ask which ones to apply, and wait. Edit nothing before the answer.

## 4. Apply what was approved

- Apply only the approved proposals, in the language and style of each file.
- Follow the project's rules for branches and commits. Without any, leave the changes uncommitted and say so.
- Check that the paths, commands and names mentioned exist.
- Push or open a pull request only when the user asks. For this skill, follow step 5.

## 5. Review this skill

Include this file in every review, under the same rule of evidence. For example:

- The user rejected a proposal: does the reason apply to future reviews? Add it as a rule.
- The user asked for an improvement that the review missed: add the signal to step 1.
- A step added nothing: shorten or remove it.

This file is shared by every project, and its source may be public:

- Keep it general. Never write in it a project name, code, or anything learned about the user or their work.
- Its source is `cafeteru/agent-skills`. Never edit the installed file: it is a copy, or a link to a clone that must stay on `main`. If there is no local clone, show the change and ask where to make it.
- Keep it under 90 lines. When it would grow past that, merge or remove rules first.

Send each approved lesson as its own pull request:

1. Fetch `origin`, and look for an open pull request with the same idea. If there is one, tell the user instead of opening another.
2. Create a branch from `origin/main` in a separate worktree, named like `improve/session-review-<topic>`, and make the change there.
3. Show the diff and the pull request text, which explains the reason in general terms. Push and open it only after the user agrees.
4. Never merge it. Give the user the link, and say that the installed skill changes only after the merge and an update.
