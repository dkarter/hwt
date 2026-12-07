package herdr

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

type Session struct {
	WorkspaceID string
	PaneID      string
	TerminalID  string
	Reused      bool
	NewSpace    bool
}

type Native struct {
	spaces []nativeSpace
}

type nativeSpace struct {
	ID      string `json:"id"`
	Folder  string `json:"folder"`
	Machine string `json:"machine"`
	Tabs    []struct {
		ID        string `json:"id"`
		Name      string `json:"name"`
		Terminals []struct {
			Address string `json:"terminal"`
			Pane    string `json:"pane"`
		} `json:"terminals"`
	} `json:"tabs"`
}

func NativeLayout() (Native, error) {
	var layout struct {
		Spaces []nativeSpace `json:"spaces"`
	}
	err := runJSON("herdr-app", &layout, "ls")
	return Native{spaces: layout.Spaces}, err
}

func (n Native) HasTerminal(id string) bool {
	for _, space := range n.spaces {
		for _, tab := range space.Tabs {
			for _, terminal := range tab.Terminals {
				if terminal.Address == id {
					return true
				}
			}
		}
	}
	return false
}

func (n Native) Workspaces() map[string]string {
	items := make(map[string]string)
	for _, space := range n.spaces {
		if space.Machine == "" {
			items[space.Folder] = space.ID
		}
	}
	return items
}

func (n Native) spaceFor(path, ownID string) (nativeSpace, error) {
	var match nativeSpace
	ambiguous := false
	for _, space := range n.spaces {
		if space.Machine != "" || canonicalPath(space.Folder) != canonicalPath(path) {
			continue
		}
		if space.ID == ownID {
			return space, nil
		}
		ambiguous = ambiguous || match.ID != ""
		match = space
	}
	if ambiguous {
		return nativeSpace{}, fmt.Errorf("multiple Herdr spaces use %s; close the duplicate spaces or use --backend git", path)
	}
	return match, nil
}

func (n Native) Open(path, label, ownID string, focus bool, review []string) (Session, error) {
	space, err := n.spaceFor(path, ownID)
	if err != nil {
		return Session{}, err
	}
	const reviewTab = "HWT Review"
	if space.ID != "" {
		for _, tab := range space.Tabs {
			if review != nil && tab.Name != reviewTab {
				continue
			}
			for _, terminal := range tab.Terminals {
				if review != nil && !nativeReviewRunning(terminal.Address, review) {
					continue
				}
				if focus {
					_, err = nativeCommand("space.select", map[string]any{"id": space.ID})
					if err != nil {
						return Session{}, err
					}
					if tab.ID != "" {
						if _, err := nativeCommand("tab.select", map[string]any{"id": tab.ID}); err != nil {
							return Session{}, err
						}
					}
				}
				return Session{WorkspaceID: space.ID, PaneID: terminal.Pane, TerminalID: terminal.Address, Reused: true}, nil
			}
		}
	}
	args := map[string]any{"name": label, "folder": path, "focus": focus}
	command := "space.new"
	if space.ID != "" {
		command = "tab.new"
		args["space"] = space.ID
	}
	if review != nil {
		args["argv"] = review
		if command == "space.new" {
			args["tab"] = reviewTab
		} else {
			args["name"] = reviewTab
		}
	}
	session, err := nativeCommand(command, args)
	session.NewSpace = command == "space.new"
	if session.WorkspaceID == "" {
		session.WorkspaceID = space.ID
	}
	if err == nil && (session.WorkspaceID == "" || session.TerminalID == "") {
		err = fmt.Errorf("Herdr Native did not return the space and terminal IDs")
	}
	if err == nil && session.PaneID == "" {
		if layout, layoutErr := NativeLayout(); layoutErr == nil {
			for _, space := range layout.spaces {
				if space.ID != session.WorkspaceID {
					continue
				}
				for _, tab := range space.Tabs {
					for _, terminal := range tab.Terminals {
						if terminal.Address == session.TerminalID {
							session.PaneID = terminal.Pane
						}
					}
				}
			}
		}
	}
	return session, err
}

func nativeReviewRunning(id string, command []string) bool {
	var terminal struct {
		State      string   `json:"state"`
		Argv       []string `json:"argv"`
		PID        int      `json:"pid"`
		CreatedMS  int64    `json:"created_ms"`
		Foreground struct {
			Name string   `json:"name"`
			Argv []string `json:"argv"`
			PID  int      `json:"pid"`
		} `json:"foreground"`
	}
	if runJSON("hc", &terminal, "get", id) != nil || terminal.State != "live" {
		return false
	}
	if terminal.Foreground.Name == filepath.Base(command[0]) {
		return true
	}
	// Native starts a login shell which launches the command, then replaces
	// itself with an interactive shell once the command exits.
	if len(terminal.Argv) < len(command) ||
		!slices.Equal(terminal.Argv[len(terminal.Argv)-len(command):], command) {
		return false
	}
	return (terminal.PID > 0 && terminal.Foreground.PID > 0 && terminal.PID != terminal.Foreground.PID) ||
		slices.Equal(terminal.Foreground.Argv, terminal.Argv) ||
		(len(terminal.Foreground.Argv) == 0 && time.Since(time.UnixMilli(terminal.CreatedMS)) < 5*time.Second)
}

func (n Native) PrepareClose(path, ownID string) func() error {
	for _, space := range n.spaces {
		if space.ID == ownID && space.Machine == "" && canonicalPath(space.Folder) == canonicalPath(path) {
			return func() error {
				_, err := nativeCommand("space.close", map[string]any{"id": ownID, "confirmed": true})
				return err
			}
		}
	}
	return nil
}

func nativeCommand(command string, params map[string]any) (Session, error) {
	args, err := json.Marshal(params)
	if err != nil {
		return Session{}, err
	}
	var reply struct {
		Space    string `json:"space"`
		Pane     string `json:"pane"`
		Terminal string `json:"terminal"`
	}
	err = runJSON("herdr-app", &reply, "do", command, string(args))
	return Session{WorkspaceID: reply.Space, PaneID: reply.Pane, TerminalID: reply.Terminal}, err
}

type coreTerminal struct {
	Address string `json:"address"`
}

func coreTerminals(path string, reviewOnly bool) ([]coreTerminal, error) {
	args := []string{"ls", "--json", "--label", "hwt.path=" + canonicalPath(path)}
	if reviewOnly {
		args = append(args, "--label", "hwt.review=true")
	}
	var reply struct {
		Terminals []coreTerminal `json:"terminals"`
	}
	err := runJSON("hc", &reply, args...)
	// Core also lists terminals on connected machines. Worktree paths are local.
	locals := slices.DeleteFunc(reply.Terminals, func(terminal coreTerminal) bool {
		return terminal.Address == "" || strings.Contains(terminal.Address, "/")
	})
	return locals, err
}

func OpenCore(path string, review []string) (Session, error) {
	terminals, err := coreTerminals(path, review != nil)
	if err != nil {
		return Session{}, err
	}
	if len(terminals) > 0 && terminals[0].Address != "" {
		return Session{TerminalID: terminals[0].Address, Reused: true}, nil
	}
	args := []string{"run", "--bg", "--json", "--outlive-parent", "--no-notify", "--cwd", path, "--label", "hwt.path=" + canonicalPath(path)}
	if review != nil {
		args = append(args, "--label", "hwt.review=true", "--", "sh", "-c", `exec "$@"`, "hwt")
		args = append(args, review...)
	}
	var terminal coreTerminal
	err = runJSON("hc", &terminal, args...)
	if err == nil && terminal.Address == "" {
		err = fmt.Errorf("Herdr Core did not return a terminal ID")
	}
	return Session{TerminalID: terminal.Address}, err
}

func PrepareCloseCore(path string) (func() error, error) {
	terminals, err := coreTerminals(path, false)
	if err != nil {
		return nil, err
	}
	return func() error {
		// Close the caller last because doing so can end hwt itself.
		caller := os.Getenv("HC_TERMINAL_ID")
		var closeErr error
		closeCaller := false
		for _, terminal := range terminals {
			if terminal.Address == "" {
				continue
			}
			if terminal.Address == caller {
				closeCaller = true
			} else {
				closeErr = errors.Join(closeErr, killCoreTerminal(terminal.Address))
			}
		}
		if closeCaller {
			closeErr = errors.Join(closeErr, killCoreTerminal(caller))
		}
		return closeErr
	}, nil
}

func killCoreTerminal(id string) error {
	_, err := (Client{Binary: "hc"}).Run("kill", id)
	var exitErr interface{ ExitCode() int }
	// The terminal might exit after discovery but before the worktree is removed.
	if errors.As(err, &exitErr) && (exitErr.ExitCode() == 3 || exitErr.ExitCode() == 11) {
		return nil
	}
	return err
}

func runJSON(binary string, result any, args ...string) error {
	data, err := (Client{Binary: binary}).Run(args...)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, result); err != nil {
		return fmt.Errorf("decode %s response: %w", binary, err)
	}
	return nil
}

func canonicalPath(path string) string {
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		return resolved
	}
	return path
}
