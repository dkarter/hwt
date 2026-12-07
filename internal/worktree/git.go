package worktree

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/dkarter/hwt/internal/herdr"
)

func SourceCheckout(client Client, cwd string) (string, error) {
	if client != nil {
		return client.SourceCheckout(cwd)
	}
	return primaryWorktree(cwd)
}

type gitWorktree struct {
	herdr.Worktree
	bare   bool
	locked bool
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
			}
		}
		items = append(items, item)
	}
	return items, nil
}

// GitListing uses the same JSON fields as the legacy Herdr listing.
func GitListing(cwd string, openWorkspaces map[string]string) (any, error) {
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
	if exists {
		err = gitRun(source, "worktree", "add", "--", path, options.Branch)
	} else {
		base, resolveErr := gitOutput(source, "rev-parse", "--verify", "--end-of-options", options.Base+"^{commit}")
		if resolveErr != nil {
			return herdr.Created{}, fmt.Errorf("resolve base %q: %w", options.Base, resolveErr)
		}
		err = gitRun(source, "worktree", "add", "-b", options.Branch, "--", path, base)
	}
	if err != nil {
		return herdr.Created{}, err
	}
	if canonical, err := filepath.EvalSymlinks(path); err == nil {
		path = canonical
	}
	return herdr.Created{Path: path}, nil
}
