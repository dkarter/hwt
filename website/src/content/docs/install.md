---
title: Install
description: Install hwt with optional Herdr integration.
---

## Requirements

hwt requires:

- Git
- macOS or Linux

[Herdr](https://herdr.dev/docs/install/) is optional. HWT detects Herdr
Native, Herdr Core, and the Herdr TUI when run from their terminals.
Use `hwt --backend git` to manage checkouts without opening a space, tab,
or terminal. Use `--backend native`, `--backend core`, `--backend herdr`,
or `--backend rex` to select an integration explicitly.

The Native backend opens a space. The Core backend prints a terminal ID
that you can use with `hc attach`. The Git backend prints the checkout path
and runs `hwt review` in the current terminal.

## Experimental Rex support

HWT detects [Rex](https://www.superlogical.com/rex/) from the current terminal.
`hwt create` and `hwt checkout` open a tab in that session, and `hwt review`
starts the configured reviewer beside the shell. HWT keeps track of the tab
it opens so it can reuse it or close it on removal.

Run `hwt open --cwd /path/to/worktree --focus` to return to a tab or open one
for an existing checkout without running setup again. CLI focus can switch
the visible tab when the calling app allows Remote Control. The optional
picker switches visible tabs without that setting.

The Rex server and HWT must see the checkout on the same host.
See the [Rex integration guide](https://github.com/dkarter/hwt/blob/main/plugins/rex/README.md)
to set up the optional picker and keybinding.

## Install with mise

```sh
mise use -g github:dkarter/hwt
```

Confirm that hwt is available:

```sh
hwt --version
```

## Build from source

```sh
git clone https://github.com/dkarter/hwt.git
cd hwt
mise install
mise run install
```

The install task writes the binary to `~/.local/bin/hwt`. Ensure that directory is on your `PATH`.

## Development builds

The standard `mise use -g github:dkarter/hwt` command excludes GitHub prereleases by default, so development builds do not change stable installations. Each development release provides an exact command like this in its release notes and workflow summary:

```sh
mise use -g github:dkarter/hwt@0.6.2-dev.20260911.42.1.gabcdef1
```

Use that exact version to test a build. Verify it with `hwt --version`, and include the full version and commit when [reporting an issue](https://github.com/dkarter/hwt/issues).

Advanced users can include prereleases in fuzzy version listings and `latest` resolution by adding this to their mise TOML configuration:

```toml
[tools]
"github:dkarter/hwt" = { version = "latest", prerelease = true }
```

## Use hwt from Herdr

The Herdr TUI plugin adds interactive actions for creating and removing
configured worktrees without leaving the TUI.

[Install and configure the Herdr plugin →](../herdr-plugin/)
