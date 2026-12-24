---
title: List worktrees
description: List the worktrees associated with a Git repository.
---

`hwt list` returns a machine-readable worktree inventory for a repository.

```sh
hwt list [--cwd PATH]
```

By default, hwt resolves the repository from the current directory. In the Herdr TUI it returns Herdr's JSON listing. Otherwise it lists Git worktrees and includes Native space IDs when available.
In [Rex (experimental)](../../install/#experimental-rex-support), live HWT tabs
in the current session include `rex_session_id`, `rex_window_id`, and
`rex_block_id` when available.

## Flags

| Flag         | Description                                         |
| ------------ | --------------------------------------------------- |
| `--cwd PATH` | Repository path. Defaults to the current directory. |

## Examples

List worktrees for the current repository:

```sh
hwt list
```

List worktrees without changing directories:

```sh
hwt list --cwd ~/code/project
```
