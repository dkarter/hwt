package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/dkarter/hwt/internal/herdr"
	"github.com/dkarter/hwt/internal/review"
	"github.com/dkarter/hwt/internal/worktree"
	"github.com/spf13/cobra"
	"golang.org/x/sys/unix"
)

type sessionBackend struct {
	legacy review.Client
	native *herdr.Native
	core   bool
}

func (a *app) worktreeBackend(cmd *cobra.Command) (sessionBackend, error) {
	switch a.backend {
	case "auto":
		if cmd.Flags().Changed("workspace") || cmd.Flags().Changed("herdr-bin") || os.Getenv("HERDR_BIN_PATH") != "" || os.Getenv("HERDR_ENV") == "1" || os.Getenv("HERDR_WORKSPACE_ID") != "" {
			return sessionBackend{legacy: a.client()}, nil
		}
		if id := os.Getenv("HC_TERMINAL_ID"); id != "" {
			if layout, err := herdr.NativeLayout(); err == nil && layout.HasTerminal(id) {
				return sessionBackend{native: &layout}, nil
			}
			return sessionBackend{core: true}, nil
		}
	case "herdr":
		return sessionBackend{legacy: a.client()}, nil
	case "native":
		layout, err := herdr.NativeLayout()
		return sessionBackend{native: &layout}, err
	case "core":
		return sessionBackend{core: true}, nil
	case "git":
	default:
		return sessionBackend{}, fmt.Errorf("unknown backend %q (choose auto, git, herdr, native, or core)", a.backend)
	}
	return sessionBackend{}, nil
}

func (b sessionBackend) checkFocus(focus bool) error {
	if focus && b.legacy == nil && b.native == nil {
		if b.core {
			return errors.New("--focus requires a Herdr window; use --reuse for an existing checkout and hc attach to view the terminal")
		}
		return errors.New("--focus requires Herdr; use --reuse for an existing checkout")
	}
	return nil
}

const nativeSpaceFile = "hwt-native-space"

func (b sessionBackend) open(path, label string, focus bool, command []string) (herdr.Session, error) {
	gitDir, err := worktree.LinkedMetadataDir(path)
	if err != nil {
		return herdr.Session{}, err
	}
	lock, err := os.OpenFile(filepath.Join(gitDir, "hwt-session.lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return herdr.Session{}, err
	}
	defer lock.Close()
	if err := unix.Flock(int(lock.Fd()), unix.LOCK_EX); err != nil {
		return herdr.Session{}, err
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

func sessionSuffix(workspace, terminal string) string {
	if workspace != "" {
		return " (workspace " + workspace + ")"
	}
	if terminal != "" {
		return " (terminal " + terminal + "; attach with hc attach " + terminal + ")"
	}
	return ""
}
