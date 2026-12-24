# worktree-lifecycle Specification

## Purpose

Create, prepare, list, and safely remove linked worktrees with or without Herdr or Rex.

## Requirements

### Requirement: Select the worktree backend

HWT SHALL detect the current terminal and support an explicit `--backend` override for worktree commands. File copies, environment preparation, and lifecycle hooks SHALL work with every backend.

#### Scenario: Worktree lifecycle without Herdr {#WT-020}

- GIVEN Git is installed and the user runs HWT from a plain shell
- WHEN the user creates, lists, reuses, removes, checks out, or reviews a worktree
- THEN HWT manages the linked checkout without a Herdr session
- AND `hwt review` runs the configured reviewer in the foreground

#### Scenario: Open and remove a Herdr Native space {#WT-021}

- GIVEN HWT runs from a terminal shown in Herdr Native
- WHEN the user creates a worktree
- THEN HWT opens a space after the worktree is prepared and returns its IDs
- AND reuse keeps the existing space
- AND removing the worktree closes the space HWT created

#### Scenario: Detect Rex and allow a backend override {#WT-022}

- GIVEN HWT runs in a terminal whose Rex block resolves on the local server
- WHEN the user creates, lists, or opens a worktree without `--backend`
- THEN HWT uses the current Rex session and reports full IDs for its live tracked tabs
- AND opening with `--focus` reuses the tracked tab and requests focus from the calling app when available
- AND `--backend git` manages only the checkout without contacting Rex
- AND an inherited Rex block that no longer resolves does not select Rex automatically

### Requirement: Optional asynchronous removal hooks

HWT SHALL accept synchronous string removal hooks and objects containing `cmd` and optional `async`, defaulting to blocking execution. Hyphenated `pre-remove` and `post-remove` aliases SHALL be supported, but not alongside their underscore equivalents.

#### Scenario: Detached removal hooks preserve files {#WT-018}

- GIVEN pre-remove and post-remove commands configured with `async: true`
- WHEN the user removes the worktree
- THEN HWT starts the commands without waiting for their completion and returns their output log paths
- AND the hooks survive CLI exit and workspace closure
- AND deletion of moved-aside files waits for asynchronous pre-remove hooks to finish
- AND asynchronous failures are logged rather than aborting removal

### Requirement: Create an explicit branch worktree

HWT SHALL create a linked worktree from exactly one free-form title, explicit branch, or ticket input.

#### Scenario: Explicit branch creation {#WT-001}

- GIVEN a valid repository, branch, and base commit
- WHEN the user runs `hwt create --branch BRANCH`
- THEN HWT creates a linked worktree and Herdr workspace from the selected base
- AND the new workspace is not focused unless `--focus` is supplied

#### Scenario: Creation arguments are exclusive {#WT-002}

- GIVEN neither a title nor `--branch`, or both forms together
- WHEN the user runs `hwt create`
- THEN HWT rejects the invocation before creating a worktree

#### Scenario: Detached base requires selection {#WT-003}

- GIVEN the source checkout has detached HEAD
- WHEN creation omits `--base`
- THEN HWT refuses creation and asks for an explicit base ref

### Requirement: Honor worktree placement

HWT SHALL apply configured directory, naming mode, prefix, and explicit path overrides to new checkouts.

#### Scenario: Configured and explicit paths {#WT-004}

- GIVEN worktree placement configuration or `--path`
- WHEN a worktree is created
- THEN HWT uses the explicit path when present
- AND otherwise derives a safe checkout name according to the configured naming policy

### Requirement: Prepare a created worktree

HWT SHALL prepare configured files, environment, post-create commands, and base metadata before reporting successful creation.

#### Scenario: Successful preparation order {#WT-005}

- GIVEN configured copy entries, environment values, and post-create commands
- WHEN HWT creates a worktree
- THEN files are prepared before the environment and ordered post-create commands
- AND the selected base is recorded for later lifecycle operations

#### Scenario: Failed preparation rolls back {#WT-006}

- GIVEN Herdr created a worktree but subsequent preparation fails
- WHEN HWT handles the failure
- THEN HWT removes the partial workspace, checkout, port allocation, and local DNS registration

#### Scenario: Structured create result {#WT-007}

- GIVEN successful creation with `--json`
- WHEN HWT completes preparation
- THEN it reports workspace and pane IDs, path, branch, base, agent, copied paths, environment, and configuration sources as JSON

### Requirement: Copy configured files once

HWT SHALL prepare configured paths only once per linked worktree, ignoring missing sources and rejecting paths outside repository boundaries.

#### Scenario: Copy configured entries {#WT-008}

- GIVEN a linked worktree with configured regular-copy, copy-on-write, or symlink entries
- WHEN the user or plugin runs `hwt copy`
- THEN existing sources are transferred with their selected strategy
- AND the worktree environment is generated

#### Scenario: Repeated or concurrent copy {#WT-009}

- GIVEN preparation already completed or another copy is in progress
- WHEN `hwt copy` runs again
- THEN HWT waits as needed and returns the original result without duplicating preparation

### Requirement: Reuse existing branch checkouts safely

HWT SHALL reuse live linked branch checkouts only when `--reuse` or `--focus` is requested, without repeating creation preparation or removing reused checkouts on failure.

#### Scenario: Reuse an open workspace {#WT-014}

- GIVEN a live linked branch checkout with an open Herdr workspace
- WHEN creation requests `--reuse` or `--focus`
- THEN HWT returns that workspace and a pane without creating another checkout
- AND only `--focus` changes focus
- AND JSON reports `reused_worktree` and `reused_workspace` as true
- AND dirty files, ticket metadata, recorded base, and allocated ports are preserved without rerunning creation hooks

#### Scenario: Open an existing checkout {#WT-015}

- GIVEN a live linked branch checkout without an open workspace
- WHEN creation requests reuse
- THEN HWT opens a workspace at that checkout rather than creating another worktree
- AND JSON reports `reused_worktree` as true and `reused_workspace` as false

#### Scenario: Diagnose stale records without broad cleanup {#WT-016}

- GIVEN a missing or prunable branch checkout
- WHEN creation inspects the record
- THEN HWT reports a nonzero stale-worktree diagnostic with the branch and path
- AND a confirmed missing unlocked linked checkout receives targeted repair argv
- AND HWT does not delete anything or prune unrelated worktree records
- AND targeted repair followed by retry permits creation

#### Scenario: Reuse failures retain the checkout {#WT-017}

- GIVEN an existing linked checkout
- WHEN inspection, opening, pane lookup, environment preparation, or focusing fails
- THEN HWT reports the error without removing the existing checkout or dirty data

### Requirement: List repository worktrees

HWT SHALL return a JSON worktree listing for the repository selected by `--cwd` or the current directory. The Herdr TUI backend SHALL return Herdr's listing unchanged.

#### Scenario: List repository worktrees {#WT-010}

- GIVEN a repository known to Herdr
- WHEN the user runs `hwt list`
- THEN HWT prints the repository's machine-readable worktree list

### Requirement: Remove worktrees safely and quickly

HWT SHALL remove only linked Git worktrees and SHALL protect dirty or locked worktrees unless force is explicit.

#### Scenario: Safe removal {#WT-011}

- GIVEN a clean unlocked linked worktree selected by current workspace or `--workspace`
- WHEN the user runs `hwt remove` or `hwt rm`
- THEN HWT unregisters Git metadata, releases ports and routes, starts bulk deletion, and runs post-remove hooks before closing its workspace
- AND HWT returns without waiting for bulk deletion

#### Scenario: Removal survives caller termination on workspace closure {#WT-019}

- GIVEN removal runs inside the linked worktree's own workspace
- WHEN closing that workspace terminates the HWT caller
- THEN Git metadata and built-in registrations are already removed and post-remove hooks have run or started
- AND the same branch can be checked out again without stale worktree repair

#### Scenario: Protected and forced removal {#WT-012}

- GIVEN a dirty or locked linked worktree
- WHEN removal runs without `--force`
- THEN HWT refuses to discard it
- AND when `--force` is explicit HWT proceeds and reports the removed workspace and path

#### Scenario: Removal lifecycle hooks {#WT-013}

- GIVEN a linked worktree with configured `pre_remove` or `post_remove` commands
- WHEN the user removes the worktree
- THEN HWT runs `pre_remove` from the linked checkout before destructive operations
- AND a failing `pre_remove` leaves the checkout and workspace intact
- AND HWT runs `post_remove` from the primary checkout after built-in cleanup
- AND both hooks receive the removed worktree's generated environment
