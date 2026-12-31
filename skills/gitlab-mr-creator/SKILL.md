---
name: gitlab-mr-creator
description: Create a GitLab merge request with the glab CLI, on gitlab.com or a self-managed instance, after checking conflicts and the exact changes. Use when the user asks to open, create or prepare a merge request in a GitLab repository.
---

# GitLab merge request creator

Needs `glab`, signed in to the host of the repository, and Git 2.38 or later. The project's own instructions and merge request templates win over this file.

## 1. Check

1. Run `git remote -v`. It gives the host and the project, which may not be gitlab.com. Check the session with `glab auth status --hostname <host>`. If it fails, ask the user to run `glab auth login --hostname <host>` in their own terminal. Never ask for a token in the chat.
2. Take the target branch from the user or the project's instructions, or else use the default branch. Never open a merge request from the target branch itself.
3. Run `git status` and tell the user about uncommitted changes: they will not be included.
4. Update the target and look at what will be sent:

   ```sh
   git fetch origin <target>
   git log --oneline origin/<target>..HEAD
   git diff --stat origin/<target>...HEAD
   ```

   Stop if there are commits or files that do not belong to the change. This happens when a branch is reused after a squash merge: start a new one from the target.
5. Check conflicts without touching working-tree files (`--write-tree` still writes a tree object to `.git/objects`, so it needs write access to `.git`). Exit status 1 means that there are conflicts; resolve them with the user first:

   ```sh
   git merge-tree --write-tree --name-only HEAD origin/<target>
   ```

6. Look for an open merge request of the same branch with `glab mr list --source-branch <branch>`. If there is one, give its link instead of creating another.

## 2. Prepare

Write the description to a temporary file outside the repository, which avoids quoting and encoding problems. Use the project's template, or this one:

```markdown
## What
## Why
## How it was tested
## Follow-up
```

- Describe only checks that were really run, and say what was not tested.
- Leave out credentials, personal data and internal details that the readers of the project should not see.
- Use `Closes` or `Resolves` with an issue only when merging must close it.

Show the user the host, project, branches, title, description, assignee and reviewers. Get explicit approval for the push and for the merge request. A request to create the merge request already approves both; show these details with the result.

## 3. Create

Push first, then create it without pushing again:

```sh
git push -u origin <branch>
glab mr create --source-branch <branch> --target-branch <target> \
  --title "<title>" --description-file <file> --assignee <user> --push=false --yes
```

Add `--draft`, `--reviewer`, `--label` or `--squash-before-merge` only when the user or the project asks. If this `glab` has no `--description-file`, ask the user to update it.

Never force a push, use `--auto-merge` or merge, unless the user asks for it for this merge request.

## 4. Verify

Run `glab mr view <number> --output json`, and check `state`, `has_conflicts`, `detailed_merge_status` and the target branch. GitLab can take a few seconds to calculate them.

Give the user the link and the real state. An open merge request is not a passing pipeline, and a passing pipeline is not a deployment. Delete the temporary file.

Before renaming or deleting a branch, check that it has no pending or running pipelines. Jobs of later stages fetch the branch again and fail with `couldn't find remote ref`.
