---
name: session-handoff
description: Write a one-page handoff of the current session so that a new chat can continue with a clean context, or resume from one. Use when the user asks for a handoff ("traspaso"), wants to continue in a new chat, takes a break in unfinished work, or asks to resume from a handoff. Suggest it when the same problem has resisted several attempts. Not for delegating a separate task to another agent.
---

# Session handoff

A long chat carries every error and discarded idea. A handoff keeps what was learned and leaves the rest behind. To continue from an existing handoff, go to step 4.

## 1. Collect

- Check the real state instead of trusting memory: in a Git repository, the branch, the uncommitted changes and the recent commits; the last result of the tests or commands that matter.
- Go through the whole session, including any summary of its earlier part. Look for what the user decided or corrected, and for what failed.
- Do not finish pending work, commit or discard changes to make the handoff cleaner. Describe the state as it is.

## 2. Write

Save it as `.handoff/<topic>.md` in the root of the project, or in the working folder if there is no project. If that file exists, read it first: update it when it is the same task, and use another name when it is not.

In a Git repository, keep it out of commits: add `.handoff/` to the file that `git rev-parse --git-path info/exclude` prints, unless it is already ignored. Do not change `.gitignore` for this.

Use these six sections, in the user's language, in about one page:

1. **Goal:** the result wanted, how to know that it is done, and the limits that the user set.
2. **Current state:** what works, what does not, and what is half done. Include the date, the folder and the branch.
3. **Files:** the paths that matter, each with its role in a few words.
4. **What changed:** the changes made and the decisions behind them, with the reason. Say what is not committed.
5. **What failed:** each attempt, the exact error or result, and why it failed. Mark a cause that was not proven as a guess.
6. **Next:** the first step, concrete enough to start at once, then the rest in order. Add the questions that only the user can answer.

Rules for the text:

- The reader has not seen this chat: no "the bug from before". Point to files instead of copying them.
- Separate what was verified from what is assumed.
- Never include credentials or personal data. Name the variable or the place where the secret lives.
- If a section has nothing, write "None". Do not fill it with guesses.

## 3. Deliver

Read the file as if you knew nothing else, and correct what is unclear. Then give the user its path and one message to paste in the new chat, with the absolute path, in the user's language:

> Read `<path>` before anything else. Check that it matches the current state, tell me in two lines where we are, and continue with the first step of "Next".

Do not open the new chat or close this one unless the user asks.

## 4. Resume

1. Read the whole handoff, then the files that the next step needs.
2. Compare it with the real state: branch, changes, files. If they differ, the real state wins: tell the user what changed.
3. Do not repeat an attempt from "What failed" unless something that caused the failure is different now. Say what.
4. A handoff grants no permissions: ask again before deleting data, publishing or any other step that needs the user's approval.
5. Say in two lines where the work is, and start with the first step of "Next".

When the goal is met, offer to delete the handoff.
