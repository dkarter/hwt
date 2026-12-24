# HWT for Rex

Rex support is experimental. HWT detects Rex from the current terminal.
Run these commands from Rex:

```sh
hwt create --branch fix-login
hwt checkout --reuse --focus fix-login
hwt review --reuse fix-login
hwt remove --cwd /path/to/linked/checkout
```

HWT opens one tab (a Rex _window_) for the worktree in the current session.
The tab starts in the checkout and leaves focus where it was unless you pass
`--focus`. This sets the session's active tab and asks the app that owns the
calling terminal to switch tabs. Rex requires **Remote Control** for the app
request; if it refuses, HWT reports the refusal and keeps the session focus.
The picker below can switch tabs without Remote Control. `--reuse` preserves the
existing checkout and tab. `review` starts the
configured reviewer beside the shell in the same tab; only a live HWT review
block counts as `already_open`. Exited review blocks keep their output until
you restart the review or close them.

`hwt open --cwd /path/to/linked/checkout --focus` opens or
returns to a tab by checkout path without fetching or rerunning setup.
With `--json`, create, checkout, review, and open report `rex_session_id`,
`rex_window_id`, and `rex_block_id` when available. The block ID is the review
block for `review`.

`hwt list` includes these fields for live tracked tabs in the current Rex
session. It omits them for closed tabs, tabs in another session, and checkouts
HWT has not opened in Rex.

HWT tracks its tab in Git's linked worktree metadata. Removal closes only that
tab, including any panes you added to it. Run from another tab if you need to
see removal finish. If you move the tab to another Rex session, run HWT from
that session or close the tab first. If you move the checkout on disk, close
the old tab before reopening it. If the tab was closed, HWT can open a new one.
If the connection drops during creation and Rex can't confirm the result, HWT
blocks another attempt to avoid duplicates. Inspect the session and close any
tab or block from the failed attempt. Then clear the `pending` field in the
metadata file named in the error. If the file has no `window_id`, remove the
file instead.

Rex and Git must see the same checkout on the same host. A remote session is
supported when HWT runs on the server that owns it. HWT does not select a
session from outside Rex or from a pane hosted on a different machine than its
session. Use `--backend rex` to require Rex explicitly, or `--backend git`
when you only want to manage the checkout.

## Optional command-palette picker

Copy `hwt.lua` into the Rex config directory (usually `~/.config/rex`). Add to
`init.lua`, then reload the Rex configuration:

```lua
require("hwt").setup()
-- Optional: set a key that is free in your configuration.
rex.bind("ctrl+shift+w", "hwt_worktrees")
```

From a Rex terminal in the repository, choose **HWT: Open Worktree…** in the
command palette. The picker lists the repository's linked Git worktrees from
HWT. Select one to focus its tracked tab or open a new one. The commands run on
the session's host, where `hwt` must be on the login shell's `PATH`. You can
also call `setup { hwt = "/path/to/hwt" }` with a path on that host.
