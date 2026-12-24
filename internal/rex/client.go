package rex

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strings"
)

const terminalCreator = "com.superlogical.terminal"

var fullIDPattern = regexp.MustCompile(`^[a-f0-9]{8}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{12}$`)

func fullID(id, kind string) bool {
	value, ok := strings.CutPrefix(id, kind+":")
	return ok && fullIDPattern.MatchString(value)
}

type Client struct {
	binary   string
	endpoint string
	hostID   string
	session  string
	owner    string
}

type block struct {
	ID      string `json:"block_id"`
	Window  string `json:"window_id"`
	Host    string `json:"host_id"`
	Creator string `json:"creator_name"`
	Owner   string `json:"owner"`
}

var errNoContext = errors.New("could not verify Rex terminal")

// Detect only selects Rex when the inherited block resolves on the server.
func Detect() (Client, bool, error) {
	if !fullID(os.Getenv("REX_BLOCK"), "block") {
		return Client{}, false, nil
	}
	client, err := Connect()
	if errors.Is(err, errNoContext) {
		return Client{}, false, nil
	}
	return client, true, err
}

func Connect() (Client, error) {
	caller := os.Getenv("REX_BLOCK")
	if !fullID(caller, "block") {
		return Client{}, errors.New("--backend rex needs a current Rex terminal (REX_BLOCK)")
	}
	binary, err := exec.LookPath("rex")
	if err != nil {
		const bundled = "/Applications/Rex.app/Contents/Helpers/Rex Server.rex/Contents/MacOS/rex"
		if runtime.GOOS != "darwin" {
			return Client{}, fmt.Errorf("%w: find Rex CLI: %w", errNoContext, err)
		}
		binary, err = exec.LookPath(bundled)
		if err != nil {
			return Client{}, fmt.Errorf("%w: Rex CLI not found on PATH or in /Applications/Rex.app", errNoContext)
		}
	}
	client := Client{binary: binary}
	var identity struct {
		Endpoint string `json:"endpoint"`
		Host     string `json:"host_id"`
		Session  string `json:"session_id"`
		Block    string `json:"block_id"`
	}
	if err := client.json(&identity, "whoami", "--json"); err != nil {
		return Client{}, fmt.Errorf("%w: %w", errNoContext, err)
	}
	if identity.Block != caller || !fullID(identity.Session, "session") {
		return Client{}, fmt.Errorf("%w: REX_BLOCK is not in a session on the connected Rex server", errNoContext)
	}
	if !strings.HasPrefix(identity.Endpoint, "unix://") || !fullIDPattern.MatchString(identity.Host) {
		return Client{}, errors.New("HWT needs a local Rex server on the same host as the checkout")
	}
	client.endpoint, client.hostID, client.session = identity.Endpoint, identity.Host, identity.Session
	blocks, err := client.blocks()
	if err != nil {
		return Client{}, err
	}
	if !client.localTerminal(blocks[caller]) {
		return Client{}, errors.New("current Rex block is not a terminal on this session's host")
	}
	client.owner = blocks[caller].Owner
	return client, nil
}

// FocusApp asks only the client that owns the calling terminal. Session focus
// works without an app, and Rex may refuse the app request on permission grounds.
func (c Client) FocusApp(window string) error {
	if !fullID(c.owner, "client") {
		return nil
	}
	_, err := c.run("--client", c.owner, "do", "session.select", "session_id="+c.session, "window_id="+window)
	return err
}

func (c Client) localTerminal(b block) bool {
	return b.Host == c.hostID && b.Creator == terminalCreator
}

func (c Client) run(args ...string) ([]byte, error) {
	flags := []string{"--autostart=false"}
	if c.endpoint != "" {
		flags = append(flags, "--server", c.endpoint)
	}
	cmd := exec.Command(c.binary, append(flags, args...)...)
	data, err := cmd.Output()
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) && len(exit.Stderr) > 0 {
			return nil, fmt.Errorf("rex %s: %s", args[0], strings.TrimSpace(string(exit.Stderr)))
		}
		return nil, fmt.Errorf("rex %s: %w", args[0], err)
	}
	return data, nil
}

func (c Client) json(result any, args ...string) error {
	data, err := c.run(args...)
	if err != nil {
		return err
	}
	if result == nil {
		return nil
	}
	if err := json.Unmarshal(data, result); err != nil {
		return fmt.Errorf("decode rex %s response: %w", args[0], err)
	}
	return nil
}

func (c Client) call(method string, params map[string]any, result any) error {
	params["session_id"] = c.session
	data, err := json.Marshal(params)
	if err != nil {
		return err
	}
	if err := c.json(result, "api", "call", "--session", c.session, method, string(data)); err != nil {
		return fmt.Errorf("%s: %w", method, err)
	}
	return nil
}

func (c Client) blocks() (map[string]block, error) {
	var reply struct {
		Blocks []block `json:"blocks"`
	}
	if err := c.json(&reply, "block", "ls", "--session", c.session, "--json", "--short=false"); err != nil {
		return nil, err
	}
	blocks := make(map[string]block, len(reply.Blocks))
	for _, b := range reply.Blocks {
		blocks[b.ID] = b
	}
	return blocks, nil
}

func (c Client) resourceExists(kind, id string) (bool, error) {
	data, err := c.run(kind, "ls", "--all", "--short=false", "--quiet")
	if err != nil {
		return false, err
	}
	for _, item := range strings.Fields(string(data)) {
		if item == id {
			return true, nil
		}
	}
	return false, nil
}

func (c Client) windows() ([]string, error) {
	var reply struct {
		Session string `json:"session_id"`
		Windows []struct {
			ID string `json:"window_id"`
		} `json:"windows"`
	}
	if err := c.json(&reply, "window", "ls", "--session", c.session, "--json", "--short=false"); err != nil {
		return nil, err
	}
	if reply.Session != c.session {
		return nil, errors.New("Rex returned a window list for a different session")
	}
	ids := make([]string, 0, len(reply.Windows))
	for _, window := range reply.Windows {
		ids = append(ids, window.ID)
	}
	return ids, nil
}

func (c Client) closeWindow(id string) error {
	// The API scopes the full ID to the session, even if someone moves the
	// tab between inspection and close.
	err := c.call("session.close_window", map[string]any{"window_id": id}, nil)
	if err == nil {
		return nil
	}
	if exists, checkErr := c.resourceExists("window", id); checkErr == nil && !exists {
		return nil
	}
	return fmt.Errorf("close Rex tab %s: %w", id, err)
}
