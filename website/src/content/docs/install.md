---
title: Install
description: Install hwt with optional Herdr integration.
---

## Requirements

hwt requires:

- Git
- macOS or Linux

[Herdr](https://herdr.dev/docs/install/) is optional. HWT detects Herdr
Native, Herdr Core, and the legacy Herdr TUI when run from their terminals.
Use `hwt --backend git` to manage worktrees without opening a Herdr space
or terminal. Use `--backend native`, `--backend core`, or `--backend herdr`
to select an integration explicitly.

The Native backend opens a space. The Core backend prints a terminal ID
that you can use with `hc attach`. The Git backend prints the checkout path
and runs `hwt review` in the current terminal.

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

The legacy Herdr TUI plugin adds interactive actions for creating and removing
configured worktrees without leaving the TUI.

[Install and configure the Herdr plugin →](../herdr-plugin/)
