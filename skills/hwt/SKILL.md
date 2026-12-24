---
name: hwt
description: Create, review, inspect, and remove configured Git worktrees with hwt, with or without Herdr or Rex.
---

# hwt

Use `hwt` for the lifecycle of configured worktrees. Do not mix it with
`git worktree remove`, workmux, or another lifecycle manager.

HWT detects the current terminal. Force checkout-only behavior with
`--backend git`, or choose `--backend native`, `--backend core`, or
`--backend herdr` (Herdr TUI). Native opens a space; Core returns a
`terminal_id` you can use with `hc attach`. HWT detects Rex terminals and opens
a tab in the current session. Use `--backend rex` to require Rex explicitly.
Native, the Herdr TUI, and Rex support `--focus`.

## Create

When a configured ticket command should choose the branch, select its name and
optionally pass an input:

```bash
hwt create --cwd <repository-path> --base <base-ref> --ticket=<name> --json '<input>'
```

Plain `--ticket` selects `ticket_commands.default` and may omit the input for an
interactive picker.

For explicit branch creation, choose a valid new branch name and run:

```bash
hwt create --cwd <repository-path> --branch <branch> --base <base-ref> --json
```

A positional value is a free-form title whose whitespace is normalized to
hyphens unless `--ticket` is passed. Ticket commands substitute the optional
value through `{input}` and map their JSON output to a branch and metadata.
Never combine `--ticket` with `--branch`.

Creation is unfocused by default. Read `path` from the JSON response; never
predict the configured path. Use the IDs returned by the selected backend.
Rex returns `rex_session_id`, `rex_window_id`, and `rex_block_id`.

Omit `--base` only when intentionally using the current branch. A detached HEAD
requires an explicit base. Use `--focus` only when the user asks to switch to the
new workspace.

## Checkout

Open a local or remote branch or PR without starting a reviewer:

```bash
hwt checkout --cwd <repository-path> --json <pull-request-url-number-or-branch>
```

Uses the original branch name and runs the complete `create` lifecycle, including
configured file copies and hooks. Pass `--reuse` to open existing work without
resetting it or repeating creation setup. Parse returned IDs and paths. Use
`--path` or `--label` to override checkout location or workspace label.

For an existing linked checkout in Rex, `hwt open --cwd PATH
--focus` returns to its tracked tab or opens one without fetching or running
setup.

## Review

Create a review workspace using the original branch name from a full GitHub pull request
URL, pull request number, or branch reference:

```bash
hwt review --cwd <repository-path> --json <pull-request-url-number-or-branch>
```

The command does not focus the workspace unless `--focus` is passed. Parse
`commit`, `path`, `workspace_id`, `pane_id`, `reused`, and `review_command.status`
from JSON instead of predicting them. Use `--remote NAME` when a branch or pull
request base remote is ambiguous. An `already_open` launch status means HWT
reused an active review session. In a plain terminal, the reviewer runs in the
foreground (`completed` on success); with `--json`, reviewer output goes to
stderr. A failed review tool launch leaves the checkout available for repair
or manual launch.

Append reviewer CLI arguments after `--`. Each value is one literal argv entry
(no shell or comma splitting). HWT flags must come before `--`.
Exact `{pr_url}` values expand to the canonical
PR URL, including for numeric selectors. For the default `[tuicr]` command:

```bash
hwt review --json 123 -- pr '{pr_url}'
```

Arguments append to, rather than replace, the configured argv. They do not
change configuration or restart an `already_open` reviewer.

Pass `--reuse` to preserve and open an existing branch or linked worktree without
resetting it or repeating creation hooks and file copies. Remote-qualified branch
selectors fetch the remote tip; unfetched plain names prefer `origin`.

## Inspect

```bash
hwt list --cwd <repository-path>
```

Use this response to discover worktree paths and workspace IDs. Do not infer
ownership from directory names.

Resolve any configured URL with `hwt url <name> [branch]`. Plain and `--json`
output never open a browser; use `--open` only when explicitly requested. Never
open database or other non-HTTP(S) URLs. `hwt url pr [branch]` uses the default
GitHub URL unless configuration replaces it. If multiple remotes exist, pass
the GitHub base repository with `--repo OWNER/REPO`. Resolve a configured
preview with `hwt url preview [branch]`. An explicit branch cannot use a
template containing `{worktree}`. Use `hwt url --json` to resolve every
available URL; PR-dependent URLs are omitted when the branch has no pull request,
while `repo` remains available when GitHub can identify the repository. The
default `repo` and `pr` entries can be overridden or disabled with `false` in
global or project configuration. They cache resolved URLs by default; use
`--refresh` when current GitHub state is required immediately. Custom template
URLs can opt into persistent caching through their `cache` setting.

## Remove

```bash
hwt remove --cwd <linked-worktree-path> --json
```

For the Herdr TUI, use `hwt remove --workspace <workspace-id> --json`.
For Rex, use `hwt remove --cwd <linked-worktree-path> --json`
from the same Rex session. This closes only the tab tracked by HWT.
Removal closes the associated HWT session and removes the linked checkout.
It keeps the Git branch. To keep the caller alive, run removal from a
terminal outside the worktree session.

Use `--force` only after reporting the dirty or locked state and receiving
explicit approval to discard it. The flag deletes uncommitted and untracked
files.

## Project Configuration

When asked to create, edit, or explain `.herdr-worktree.yaml`, load the bundled
reference with `hwt skill config`. Do not load it for ordinary create, list, or
remove operations.

If syntax may differ from this skill, treat the installed CLI as authoritative:

```bash
hwt --help
hwt <command> --help
```
