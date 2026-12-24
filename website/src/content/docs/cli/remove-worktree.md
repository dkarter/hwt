---
title: Remove worktree
description: Safely remove linked worktrees without waiting for large dependency trees.
---

`hwt remove` removes a linked worktree and closes its HWT-managed session, if any. `hwt rm` is an alias.

```sh
hwt remove [flags]
```

In a plain shell, Herdr Native, or Herdr Core, run it from the linked worktree
or provide its path. In [Rex (experimental)](../../install/#experimental-rex-support),
use the checkout path from another tab in the same session. HWT closes only the
tab it tracks for the checkout.

In the Herdr TUI, bare `hwt remove` targets the current
workspace regardless of the current directory. To remove another workspace,
pass its ID explicitly:

```sh
hwt remove --cwd /path/to/worktree
hwt remove --workspace w_8Jx2
```

## Why removal is fast

Deleting a large worktree synchronously can take a long time when directories such as `node_modules`, `deps`, or build caches contain hundreds of thousands of entries. The terminal remains blocked while the filesystem walks and deletes every file.

hwt keeps that wait out of the critical path:

1. It validates that the checkout is a linked worktree and checks its Git metadata.
2. Unless `--force` is set, it refuses locked worktrees and checkouts with uncommitted or untracked files.
3. It atomically renames the checkout into a temporary sibling directory on the same filesystem.
4. It removes the small Git worktree metadata entry.
5. It starts a detached background deletion for the renamed directory.
6. It releases the worktree's registered ports, runs post-remove hooks, and closes the managed session without waiting for the recursive delete.

If the background process cannot start, hwt can fall back to finishing the cleanup synchronously. If removing Git metadata fails, hwt attempts to move the checkout back into place.

This fast remove path is a key difference from waiting for Herdr's built-in worktree removal to synchronously delete a dependency-heavy checkout.

## Removal hooks

`pre_remove` runs from the linked checkout before removal; `post_remove` runs from
the primary checkout after metadata, route, and port cleanup. Strings are the
normal synchronous format. Opt individual commands into background execution:

```yaml
pre_remove:
  - cmd: pitchfork stop --local
    async: true
post_remove:
  - cmd: echo 'worktree removed'
    async: true
```

Async hooks survive closure of the workspace and CLI exit. HWT reports output log
paths (also available as `async_logs` in JSON). Blocking failures retain their
existing behavior; async failures are recorded in logs. Background file deletion
waits for async pre-remove hooks to finish, without delaying the CLI. If background
cleanup cannot start while async pre-remove hooks are running, HWT retains the
moved-aside directory and reports an error rather than deleting files in use.

The checkout is renamed and its Git metadata removed while async pre-remove jobs
run. Keep path- or Git-sensitive cleanup synchronous. See
[configuration](../../configuration/#pre_remove) for aliases and execution details.

## Flags

| Flag                 | Description                                                                          |
| -------------------- | ------------------------------------------------------------------------------------ |
| `--cwd PATH`         | Linked checkout path. Defaults to the current directory (Git, Native, Core, or Rex). |
| `-w, --workspace ID` | Workspace ID. Defaults to the current workspace (Herdr TUI).                         |
| `-f, --force`        | Remove a dirty or locked worktree.                                                   |
| `--json`             | Print machine-readable output.                                                       |

:::caution
`--force` bypasses the dirty and locked checks. It can permanently remove uncommitted and untracked files.
:::
