package worktree

import (
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/dkarter/hwt/internal/herdr"
	"github.com/dkarter/hwt/internal/session"
)

const gitAllocationLockPrefix = "hwt-creating-"

func SourceCheckout(client Client, cwd string) (string, error) {
	if client != nil {
		return client.SourceCheckout(cwd)
	}
	return primaryWorktree(cwd)
}

type gitWorktree struct {
	herdr.Worktree
	bare       bool
	locked     bool
	lockReason string
}

func gitWorktrees(cwd string) ([]gitWorktree, error) {
	output, err := gitOutput(cwd, "worktree", "list", "--porcelain", "-z")
	if err != nil {
		return nil, err
	}
	var items []gitWorktree
	for _, record := range strings.Split(output, "\x00\x00") {
		fields := strings.Split(record, "\x00")
		path, ok := strings.CutPrefix(fields[0], "worktree ")
		if !ok {
			continue
		}
		item := gitWorktree{Worktree: herdr.Worktree{Path: path, Linked: len(items) > 0}}
		for _, field := range fields[1:] {
			switch key, value, _ := strings.Cut(field, " "); key {
			case "branch":
				item.Branch = strings.TrimPrefix(value, "refs/heads/")
			case "detached":
				item.Detached = true
			case "prunable":
				item.Prunable = true
			case "bare":
				item.bare = true
			case "locked":
				item.locked = true
				item.lockReason = value
			}
		}
		items = append(items, item)
	}
	return items, nil
}

// GitListing uses the same JSON fields as the Herdr TUI listing.
func GitListing(cwd string, openWorkspaces map[string]string, rexTab func(string, string) session.RexIDs) (any, error) {
	items, err := gitWorktrees(cwd)
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, fmt.Errorf("Git did not report a primary worktree")
	}
	rows := make([]map[string]any, 0, len(items))
	for _, item := range items {
		row := map[string]any{
			"path": item.Path, "branch": item.Branch, "is_linked_worktree": item.Linked,
			"is_detached": item.Detached, "is_prunable": item.Prunable, "is_bare": item.bare,
			"is_locked": item.locked, "open_workspace_id": nil,
		}
		for path, id := range openWorkspaces {
			if samePath(path, item.Path) {
				row["open_workspace_id"] = id
				break
			}
		}
		if rexTab != nil && item.Linked && !item.Prunable {
			if path, gitDir, err := LinkedCheckout(item.Path); err == nil {
				ids := rexTab(path, gitDir)
				if ids.RexWindowID != "" {
					row["rex_session_id"], row["rex_window_id"] = ids.RexSessionID, ids.RexWindowID
					if ids.RexBlockID != "" {
						row["rex_block_id"] = ids.RexBlockID
					}
				}
			}
		}
		rows = append(rows, row)
	}
	return map[string]any{"result": map[string]any{
		"source": map[string]string{"source_checkout_path": items[0].Path}, "worktrees": rows,
	}}, nil
}

func addGitWorktree(source, path string, options CreateOptions) (herdr.Created, error) {
	exists, err := gitBranchExists(source, options.Branch)
	if err != nil {
		return herdr.Created{}, err
	}
	if exists && options.Ticket != "" {
		return herdr.Created{}, fmt.Errorf("ticket command returned branch %q, but that local branch already exists", options.Branch)
	}
	// Git can fail in post-checkout after it has registered the worktree.
	// Give this allocation a unique lock reason so we can identify it even
	// on failure, while leaving checkout and hook execution to Git.
	lockReason := gitAllocationLockPrefix + rand.Text()
	args := []string{"worktree", "add", "--lock", "--reason", lockReason}
	var base string
	if exists {
		args = append(args, "--", path, options.Branch)
	} else {
		base, err = gitOutput(source, "rev-parse", "--verify", "--end-of-options", options.Base+"^{commit}")
		if err != nil {
			return herdr.Created{}, fmt.Errorf("resolve base %q: %w", options.Base, err)
		}
		if options.Ticket != "" {
			// Git may delete the worktree registration on a checkout failure.
			// Create the ticket branch separately so we know if we own it.
			if err := gitRun(source, "branch", "--", options.Branch, base); err != nil {
				return herdr.Created{}, err
			}
			args = append(args, "--", path, options.Branch)
		} else {
			args = append(args, "-b", options.Branch, "--", path, base)
		}
	}
	err = gitRun(source, args...)
	if canonical, err := filepath.EvalSymlinks(path); err == nil {
		path = canonical
	}
	if err != nil {
		return herdr.Created{}, errors.Join(err, rollbackGitAllocation(source, path, options, base, lockReason))
	}
	if err := gitRun(source, "worktree", "unlock", "--", path); err != nil {
		return herdr.Created{}, errors.Join(err, rollbackGitAllocation(source, path, options, base, lockReason))
	}
	return herdr.Created{Path: path}, nil
}

func rollbackGitAllocation(source, path string, options CreateOptions, base, lockReason string) error {
	worktrees, err := gitWorktrees(source)
	if err != nil {
		return fmt.Errorf("inspect worktrees for rollback: %w", err)
	}
	ownsCheckout := false
	branchCheckouts := 0
	for _, worktree := range worktrees {
		if worktree.Linked && worktree.lockReason == lockReason && samePath(worktree.Path, path) {
			ownsCheckout = true
		}
		if worktree.Branch == options.Branch {
			branchCheckouts++
		}
	}
	if !ownsCheckout {
		if options.Ticket == "" || branchCheckouts != 0 {
			return nil
		}
		if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
			return nil
		}
		ref, err := gitOutput(source, "rev-parse", "--verify", "refs/heads/"+options.Branch)
		if err != nil || ref != base {
			return nil
		}
		// Git cleaned up an allocation that failed before post-checkout.
		// Reserve the branch again without checking out files or firing the hook.
		if err := gitRun(source, "worktree", "add", "--no-checkout", "--lock", "--reason", lockReason, "--", path, options.Branch); err != nil {
			return fmt.Errorf("reserve failed ticket checkout for rollback: %w", err)
		}
		branchCheckouts = 1
	}
	var branchErr error
	if options.Ticket != "" && branchCheckouts == 1 {
		ref := "refs/heads/" + options.Branch
		head, headErr := gitOutput(path, "symbolic-ref", "--quiet", "HEAD")
		current, currentErr := gitOutput(source, "rev-parse", "--verify", ref)
		if headErr == nil && head == ref && currentErr == nil && current == base {
			// Keep this checkout registered until the compare-and-delete,
			// so another checkout cannot claim the branch while we own it.
			if err := gitRun(source, "update-ref", "--no-deref", "-d", ref, base); err != nil {
				branchErr = fmt.Errorf("rollback ticket branch: %w", err)
			}
		}
	}
	removeErr := gitRun(source, "worktree", "remove", "--force", "--force", "--", path)
	if removeErr != nil {
		removeErr = fmt.Errorf("rollback worktree: %w", removeErr)
	}
	return errors.Join(branchErr, removeErr)
}
