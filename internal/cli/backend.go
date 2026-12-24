package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/dkarter/hwt/internal/herdr"
	"github.com/dkarter/hwt/internal/review"
	"github.com/dkarter/hwt/internal/rex"
	"github.com/dkarter/hwt/internal/session"
	"github.com/dkarter/hwt/internal/worktree"
	"github.com/spf13/cobra"
)

type sessionBackend struct {
	tui    review.Client
	native *herdr.Native
	core   bool
	rex    *rex.Client
	stderr io.Writer
}

func (a *app) worktreeBackend(cmd *cobra.Command) (sessionBackend, error) {
	switch a.backend {
	case "auto":
		// The TUI runs inside another terminal and can inherit its Rex or
		// Core context. Explicit Herdr selectors also take precedence.
		if cmd.Flags().Changed("workspace") || cmd.Flags().Changed("herdr-bin") || os.Getenv("HERDR_ENV") == "1" {
			return sessionBackend{tui: a.client()}, nil
		}
		if client, detected, err := rex.Detect(); detected {
			return sessionBackend{rex: &client, stderr: cmd.ErrOrStderr()}, err
		}
		if os.Getenv("HERDR_BIN_PATH") != "" || os.Getenv("HERDR_WORKSPACE_ID") != "" {
			return sessionBackend{tui: a.client()}, nil
		}
		if id := os.Getenv("HC_TERMINAL_ID"); id != "" {
			if layout, err := herdr.NativeLayout(); err == nil && layout.HasTerminal(id) {
				return sessionBackend{native: &layout}, nil
			}
			return sessionBackend{core: true}, nil
		}
	case "herdr":
		return sessionBackend{tui: a.client()}, nil
	case "native":
		layout, err := herdr.NativeLayout()
		return sessionBackend{native: &layout}, err
	case "core":
		return sessionBackend{core: true}, nil
	case "rex":
		client, err := rex.Connect()
		return sessionBackend{rex: &client, stderr: cmd.ErrOrStderr()}, err
	case "git":
	default:
		return sessionBackend{}, fmt.Errorf("unknown backend %q (choose auto, git, herdr, native, core, or rex)", a.backend)
	}
	return sessionBackend{}, nil
}

func (b sessionBackend) checkFocus(focus bool) error {
	if focus && b.tui == nil && b.native == nil && b.rex == nil {
		if b.core {
			return errors.New("--focus requires a Herdr window; use --reuse for an existing checkout and hc attach to view the terminal")
		}
		return errors.New("--focus requires Herdr or Rex; use --reuse for an existing checkout")
	}
	return nil
}

const nativeSpaceFile = "hwt-native-space"

func (b sessionBackend) usesSession() bool {
	return b.native != nil || b.core || b.rex != nil
}

func (b sessionBackend) open(path, label string, focus bool, command []string) (session.Result, error) {
	path, gitDir, err := worktree.LinkedCheckout(path)
	if err != nil {
		return session.Result{}, err
	}
	return b.openCheckout(path, gitDir, label, focus, command)
}

func (b sessionBackend) openCheckout(path, gitDir, label string, focus bool, command []string) (session.Result, error) {
	lock, err := worktree.LockSession(gitDir)
	if err != nil {
		return session.Result{}, err
	}
	defer lock.Close()
	if root, current, err := worktree.LinkedCheckout(path); err != nil || root != path || current != gitDir {
		return session.Result{}, fmt.Errorf("worktree metadata changed for %s; retry opening it", path)
	}
	if b.rex != nil {
		result, err := b.rex.Open(gitDir, path, label, focus, command)
		if err == nil && focus {
			if focusErr := b.rex.FocusApp(result.RexWindowID); focusErr != nil {
				fmt.Fprintf(b.stderr, "Rex session focused; could not switch the tab in the app: %v\n", focusErr)
			}
		}
		return result, err
	}
	if b.native != nil {
		layout, err := herdr.NativeLayout()
		if err != nil {
			return herdr.Session{}, err
		}
		ownID, err := nativeSpaceID(gitDir)
		if err != nil {
			return herdr.Session{}, err
		}
		session, err := layout.Open(path, label, ownID, focus, command)
		if session.NewSpace && session.WorkspaceID != "" {
			err = errors.Join(err, os.WriteFile(filepath.Join(gitDir, nativeSpaceFile), []byte(session.WorkspaceID+"\n"), 0o600))
		}
		return session, err
	}
	return herdr.OpenCore(path, command)
}

func (b sessionBackend) prepareClose(path, gitDir string) (func() error, error) {
	if b.rex != nil {
		return b.rex.PrepareClose(gitDir)
	}
	if b.native != nil {
		id, err := nativeSpaceID(gitDir)
		if err != nil || id == "" {
			return nil, err
		}
		layout, err := herdr.NativeLayout()
		if err != nil {
			return nil, err
		}
		return layout.PrepareClose(path, id), nil
	}
	if b.core {
		return herdr.PrepareCloseCore(path)
	}
	return nil, nil
}

func nativeSpaceID(gitDir string) (string, error) {
	data, err := os.ReadFile(filepath.Join(gitDir, nativeSpaceFile))
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	return strings.TrimSpace(string(data)), err
}

func sessionSuffix(workspace, terminal, rexWindow string) string {
	if rexWindow != "" {
		return " (Rex tab " + rexWindow + ")"
	}
	if workspace != "" {
		return " (workspace " + workspace + ")"
	}
	if terminal != "" {
		return " (terminal " + terminal + "; attach with hc attach " + terminal + ")"
	}
	return ""
}
