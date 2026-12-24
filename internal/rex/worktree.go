package rex

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"

	"github.com/dkarter/hwt/internal/session"
)

const ownershipFile = "hwt-rex-v1.json"

type ownership struct {
	Host     string `json:"host_id"`
	Endpoint string `json:"endpoint"`
	Path     string `json:"path"`
	Window   string `json:"window_id"`
	Shell    string `json:"shell_block_id"`
	Review   string `json:"review_block_id,omitempty"`
	Pending  string `json:"pending,omitempty"`
}

func readOwnership(gitDir string) (ownership, error) {
	var own ownership
	data, err := os.ReadFile(filepath.Join(gitDir, ownershipFile))
	if errors.Is(err, os.ErrNotExist) {
		return own, nil
	}
	if err != nil {
		return own, err
	}
	if err := json.Unmarshal(data, &own); err != nil {
		return own, fmt.Errorf("decode Rex ownership: %w", err)
	}
	if own.Pending != "" {
		return own, fmt.Errorf("Rex did not confirm creation of a %s for this checkout; inspect Rex before clearing the pending operation in %s", own.Pending, filepath.Join(gitDir, ownershipFile))
	}
	if !fullIDPattern.MatchString(own.Host) || own.Endpoint == "" || !filepath.IsAbs(own.Path) ||
		!fullID(own.Window, "window") || !fullID(own.Shell, "block") ||
		(own.Review != "" && !fullID(own.Review, "block")) {
		return own, errors.New("invalid Rex worktree ownership metadata")
	}
	return own, nil
}

func writeOwnership(gitDir string, own ownership) error {
	file, err := os.CreateTemp(gitDir, "."+ownershipFile+".*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	if err := json.NewEncoder(file).Encode(own); err != nil {
		file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(file.Name(), filepath.Join(gitDir, ownershipFile))
}

// ownedWindow locates a previously recorded window. A window moved into the
// current session is usable; one in another session is never replaced or closed.
func (c Client) ownedWindow(own ownership) (bool, error) {
	if own.Window == "" {
		return false, nil
	}
	if own.Host != c.hostID {
		return false, fmt.Errorf("Rex tab %s is tracked on another host or account", own.Window)
	}
	if own.Endpoint != c.endpoint {
		return false, fmt.Errorf("Rex tab %s is tracked on another Rex server", own.Window)
	}
	windows, err := c.windows()
	if err != nil {
		return false, err
	}
	if slices.Contains(windows, own.Window) {
		return true, nil
	}
	exists, err := c.resourceExists("window", own.Window)
	if exists {
		return false, fmt.Errorf("Rex tab %s is in another session; run hwt there or close the tab first", own.Window)
	}
	return false, err
}

func (c Client) PrepareClose(gitDir string) (func() error, error) {
	own, err := readOwnership(gitDir)
	if err != nil {
		return nil, err
	}
	present, err := c.ownedWindow(own)
	if !present || err != nil {
		return nil, err
	}
	return func() error { return c.closeWindow(own.Window) }, nil
}

// TrackedTabs snapshots the current session. A listing never infers ownership
// from a tab's label or from a terminal's working directory.
func (c Client) TrackedTabs() (func(string, string) session.RexIDs, error) {
	windows, err := c.windows()
	if err != nil {
		return nil, err
	}
	blocks, err := c.blocks()
	if err != nil {
		return nil, err
	}
	return func(path, gitDir string) session.RexIDs {
		own, err := readOwnership(gitDir)
		if err != nil || own.Host != c.hostID || own.Endpoint != c.endpoint ||
			own.Path != path || !slices.Contains(windows, own.Window) {
			return session.RexIDs{}
		}
		ids := session.RexIDs{RexSessionID: c.session, RexWindowID: own.Window}
		for _, id := range []string{own.Shell, own.Review} {
			if b := blocks[id]; b.Window == own.Window && c.localTerminal(b) {
				ids.RexBlockID = id
				break
			}
		}
		return ids
	}, nil
}

// Open is called with the linked worktree's session lock held.
func (c Client) Open(gitDir, path, label string, focus bool, command []string) (session.Result, error) {
	own, err := readOwnership(gitDir)
	if err != nil {
		return session.Result{}, err
	}
	present, err := c.ownedWindow(own)
	if err != nil {
		return session.Result{}, err
	}
	if !present {
		// Opening a replacement shell tab would also discard the old
		// reviewer ID. Preserve it while the block still exists anywhere.
		if err := c.checkMovedReviewer(own.Review); err != nil {
			return session.Result{}, err
		}
		own, err = c.createTracked(gitDir, ownership{Host: c.hostID, Endpoint: c.endpoint, Path: path}, label, focus, nil)
		if err != nil {
			return session.Result{}, err
		}
	} else if own.Path != path {
		return session.Result{}, fmt.Errorf("worktree moved from %s; close Rex tab %s before reopening it", own.Path, own.Window)
	}
	result := session.Result{RexIDs: session.RexIDs{RexSessionID: c.session, RexWindowID: own.Window}}
	var blocks map[string]block
	if !present {
		result.RexBlockID = own.Shell
	} else {
		blocks, err = c.blocks()
		if err != nil {
			return result, err
		}
		if b := blocks[own.Shell]; b.Window == own.Window && c.localTerminal(b) {
			result.RexBlockID = own.Shell
		}
	}
	if command == nil {
		result.Reused = present
		if result.RexBlockID == "" {
			own, err = c.createTracked(gitDir, own, "", focus, nil)
			result.RexBlockID = own.Shell
		} else if focus && present {
			err = c.call("session.focus_window", map[string]any{"window_id": own.Window}, nil)
		}
		return result, err
	}
	if own.Review != "" && blocks[own.Review].ID == "" {
		if err := c.checkMovedReviewer(own.Review); err != nil {
			return result, err
		}
	}
	if reviewBlock := blocks[own.Review]; own.Review != "" && c.localTerminal(reviewBlock) {
		if reviewBlock.Window != own.Window {
			return result, fmt.Errorf("review block %s was moved out of its HWT tab; close it before restarting review", own.Review)
		}
		var process struct {
			LastExit json.RawMessage `json:"last_exit"`
		}
		if err := c.json(&process, "block", "call", "--session", c.session, "--block", own.Review, "process"); err != nil {
			return result, err
		}
		if string(process.LastExit) == "null" {
			result.Reused, result.RexBlockID = true, own.Review
			if focus {
				err = c.call("session.focus_window", map[string]any{"window_id": own.Window}, nil)
			}
			return result, err
		}
		if len(process.LastExit) == 0 {
			return result, errors.New("Rex did not report reviewer process state")
		}
	}
	previous := own.Review
	own, err = c.createTracked(gitDir, own, "HWT Review", focus, command)
	if err != nil {
		return result, err
	}
	result.RexBlockID = own.Review
	if b := blocks[previous]; previous != "" && b.Window == own.Window && c.localTerminal(b) {
		if err := c.closeBlock(previous); err != nil {
			return result, fmt.Errorf("new reviewer started, but closing old block %s failed: %w", previous, err)
		}
	}
	return result, nil
}

func (c Client) checkMovedReviewer(id string) error {
	if id == "" {
		return nil
	}
	exists, err := c.resourceExists("block", id)
	if err != nil {
		return err
	}
	if exists {
		return fmt.Errorf("review block %s still exists outside its HWT tab; close it before reopening", id)
	}
	return nil
}

func (c Client) closeBlock(id string) error {
	_, err := c.run("block", "close", "--session", c.session, id)
	return err
}

func terminalLayout(path, label string, command []string) map[string]any {
	options := map[string]any{"cwd": path}
	if command != nil {
		options["command"] = command
		options["exit"] = map[string]bool{"on_completion": false}
	}
	return map[string]any{"block": map[string]any{
		"flavor": terminalCreator + ".shell", "label": label, "options": options,
	}}
}

type creation struct {
	Window string   `json:"window_id"`
	Blocks []string `json:"block_ids"`
}

// Record the attempt before mutating Rex. If neither reply arrives, leave the
// marker in place; Rex's retry key expires, so a later invocation must not
// blindly create another tab or start the reviewer again.
func (c Client) createTracked(gitDir string, own ownership, label string, focus bool, command []string) (ownership, error) {
	next := own
	method := "session.new_split"
	params := map[string]any{"focus": focus}
	switch {
	case own.Window == "":
		method = "session.new_window"
		next.Pending = "tab"
		params["window_label"] = label
		label = ""
	case command != nil:
		next.Pending = "review block"
	default:
		next.Pending = "shell block"
	}
	if own.Window != "" {
		params["window_id"], params["direction"], params["side"] = own.Window, "horizontal", "after"
	}
	params["layout"] = terminalLayout(own.Path, label, command)
	if err := writeOwnership(gitDir, next); err != nil {
		return ownership{}, fmt.Errorf("record pending Rex creation: %w", err)
	}
	restore := func() error {
		if own.Window == "" {
			return os.Remove(filepath.Join(gitDir, ownershipFile))
		}
		return writeOwnership(gitDir, own)
	}
	reply, rejected, err := c.create(method, params)
	if err != nil {
		if rejected {
			err = errors.Join(err, restore())
		} else {
			err = fmt.Errorf("%w (Rex creation was not confirmed; inspect Rex before retrying)", err)
		}
		return ownership{}, err
	}
	if own.Window == "" {
		next.Window = reply.Window
	}
	id := reply.Blocks[0]
	if command == nil {
		next.Shell = id
	} else {
		next.Review = id
	}
	next.Pending = ""
	if err := writeOwnership(gitDir, next); err != nil {
		var closeErr error
		if own.Window == "" {
			closeErr = c.closeWindow(next.Window)
		} else {
			closeErr = c.closeBlock(id)
		}
		if closeErr == nil {
			closeErr = restore()
		}
		return ownership{}, errors.Join(fmt.Errorf("record Rex creation %s: %w", id, err), closeErr)
	}
	return next, nil
}

// These are explicit server rejections. A connection failure or malformed
// success reply does not tell us whether the request created a resource.
var rejectedCreation = regexp.MustCompile(`\(status=(400|401|403|404|409) code=[a-z_]+\)$`)

func (c Client) create(method string, params map[string]any) (creation, bool, error) {
	params["idempotency_key"] = "hwt-" + rand.Text()
	var reply creation
	err := c.call(method, params, &reply)
	if err != nil {
		if rejectedCreation.MatchString(err.Error()) {
			return reply, true, err
		}
		// A lost reply can be retried safely with the same request key.
		reply = creation{}
		err = c.call(method, params, &reply)
	}
	if err != nil {
		return reply, false, err
	}
	if len(reply.Blocks) != 1 || !fullID(reply.Blocks[0], "block") ||
		(method == "session.new_window" && !fullID(reply.Window, "window")) ||
		(method == "session.new_split" && reply.Window != "" && reply.Window != params["window_id"]) {
		return reply, false, errors.New("Rex returned invalid creation IDs")
	}
	return reply, false, nil
}
