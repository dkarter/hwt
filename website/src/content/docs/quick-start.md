---
title: Quick start
description: Create and remove your first configured Git worktree.
---

Run these commands inside a Git repository.

## Create a worktree

```sh
hwt create --branch feat/my-change
```

hwt uses the current branch as the base, prepares a linked worktree, and prints its path. In Herdr Native or the Herdr TUI it also opens a space or workspace. Herdr Core starts a persistent terminal and prints the ID for `hc attach`.

In [Rex (experimental)](../install/#experimental-rex-support), hwt opens a tab in the current session.

In Herdr Native, the Herdr TUI, or Rex, request focus with `--focus`:

```sh
hwt create --branch feat/my-change --focus
```

## Add repository setup

Generate `.herdr-worktree.yaml`:

```sh
hwt config init
```

Then describe what each new checkout needs:

```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/dkarter/hwt/main/schema/herdr-worktree.schema.json
agent: opencode --port
files:
  copy:
    - .env.local
post_create:
  - mise install
```

Validate the resolved global and repository configuration:

```sh
hwt config validate
```

## Inspect worktrees

```sh
hwt list
```

## Remove the worktree

From inside the worktree:

```sh
hwt remove
```

In the Herdr TUI, run bare `hwt remove` from the workspace you want to remove.
Changing directories does not change which workspace it targets.

From elsewhere, provide the checkout path or, in the Herdr TUI, the workspace ID:

```sh
hwt remove --cwd /path/to/worktree
hwt remove --workspace w_8Jx2
```

hwt refuses to remove a dirty or locked worktree. Review the checkout before using `--force`.
