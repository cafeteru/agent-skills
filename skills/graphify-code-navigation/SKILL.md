---
name: graphify-code-navigation
description: Find definitions, callers, tests and the impact of a change through a local Graphify graph of the repository. Use when the project uses Graphify or the user asks for it, and to set it up in a project. Not for plain text searches, or for repositories without Graphify unless the user asks.
---

# Graphify code navigation

Needs the `graphify` command. The project's own instructions win over this file. If the command is missing, say so and use normal search: do not install it without asking.

## 1. Refresh the graph first

Run this from the root of the current checkout, before the first query of a task and again after editing code:

```sh
graphify update .
```

- It builds the graph when there is none. It reads the code locally, without an LLM.
- Do it even when `graphify-out/` exists. Each Git worktree has its own graph, and Graphify's git hooks skip linked worktrees, so the graph there can be missing or old.
- If it refuses to write a graph with fewer nodes, check that the code was really removed, and then add `--force`.
- For a repository that does not use Graphify, such as a clone that you only want to read, set `GRAPHIFY_OUT` to a folder outside it, for every command. The clone then stays unchanged.

## 2. Ask the narrowest question

| To know | Command |
| --- | --- |
| Where something is defined | `graphify def NAME` |
| Who calls it, or what it calls | `graphify callers NAME`, `graphify callees NAME` |
| Which tests use it | `graphify tests NAME` |
| What a change can affect | `graphify affected "NAME"` |
| What a file contains, or who imports it | `graphify outline FILE`, `graphify importers FILE` |
| How two things connect | `graphify path "A" "B"` |
| How a feature is spread over files | `graphify query "<question>"` |

- For an ambiguous name, such as an interface method and its implementations, use `Class.method` or `FILE:NAME`.
- `query` matches words against names: use names from the code, not a general description.
- If `query` says `TRUNCATED` or shows no relationships, repeat it with `--depth 1` or a narrower question before raising `--budget`.

## 3. Do not trust an empty answer

The graph can miss symbols and calls, and how many depends on the language. `callers` compares its answer with a text search only when ripgrep (`rg`) is installed; otherwise it prints a note.

Calls through an interface are a common gap: `callers` of an implementation can be empty, and `chain` can report no path. Query the interface method or use `affected`, and split a chain at the interface.

To install ripgrep on Windows, after asking: `winget install -e --id BurntSushi.ripgrep.MSVC`. Then restart the terminal or the assistant, so that it finds `rg`.

Before you rename or delete something, or say that it is unused, confirm with a text search. Read the code before you edit it: the graph says where to look, not what the code does.

## 4. Protect data and instructions

- Keep private data out of the graph: exports, backups, dumps and credentials. JSON files can be indexed. List them in `.graphifyignore`, and test the pattern with an invented file.
- `graphify-out/` holds names and paths of the project. Check that Git ignores it before a commit.
- `graphify extract` and `graphify label` can send content to an LLM provider. Ask first, and say which provider.
- `graphify install`, `graphify hook install` and `graphify <assistant> install` write skills, instruction files or hooks. Ask first, and show what changed.
- `graphify hook install` also adds a line to `.gitattributes`, which is usually tracked.
- Git hooks live in `.git/hooks`, so they are installed once for each clone and machine. They do not refresh a graph that you keep outside the repository with `GRAPHIFY_OUT`.

## 5. Set it up in a project

Only when the user asks:

1. Add `graphify-out/` to `.gitignore`, and the private files to `.graphifyignore`.
2. Try three real questions with `--depth 1` and `--depth 2`. If one works better, save it in `.graphifyrc`, for example `query_depth=1`.
3. Commit `.graphifyrc` and `.graphifyignore`. A pattern such as `.graphify*` in `.gitignore` hides them: add exceptions.
4. Add one line to the project's instructions, which says to refresh the graph before the first query. Do not copy this file there.
