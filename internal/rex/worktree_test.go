package rex

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	testSession = "session:00000000-0000-0000-0000-000000000001"
	testHost    = "00000000-0000-0000-0000-000000000002"
	testWindow  = "window:00000000-0000-0000-0000-000000000003"
	testShell   = "block:00000000-0000-0000-0000-000000000004"
	testReview  = "block:00000000-0000-0000-0000-000000000005"
)

func testClient(t *testing.T) Client {
	t.Helper()
	dir := t.TempDir()
	binary := filepath.Join(dir, "rex")
	t.Setenv("REX_LOG", filepath.Join(dir, "calls"))
	t.Setenv("REX_WINDOWS", `{"session_id":"`+testSession+`","windows":[{"window_id":"`+testWindow+`"}]}`)
	t.Setenv("REX_ALL_WINDOWS", testWindow)
	t.Setenv("REX_BLOCKS", `{"blocks":[{"block_id":"`+testShell+`","window_id":"`+testWindow+`","host_id":"`+testHost+`","creator_name":"com.superlogical.terminal"}]}`)
	t.Setenv("REX_SPLIT", `{"block_ids":["`+testReview+`"]}`)
	t.Setenv("REX_PROCESS", `{"last_exit":null}`)
	script := `#!/bin/sh
printf '%s\n' "$*" >> "$REX_LOG"
shift 3
case "$1 $2" in
  "window ls")
    if [ "$3" = --all ]; then printf '%s\n' "$REX_ALL_WINDOWS"; else printf '%s' "$REX_WINDOWS"; fi ;;
  "block ls")
    if [ "$3" = --all ]; then printf '%s\n' "$REX_ALL_BLOCKS"; else printf '%s' "$REX_BLOCKS"; fi ;;
  "block call") printf '%s' "$REX_PROCESS" ;;
  "api call")
    case "$5" in
      session.new_split) printf '%s' "$REX_SPLIT" ;;
      session.new_window) printf '%s' "$REX_NEW_WINDOW" ;;
      session.close_window|session.focus_window) printf '{}' ;;
      *) exit 1 ;;
    esac ;;
  *) exit 1 ;;
esac
`
	if err := os.WriteFile(binary, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	return Client{binary: binary, endpoint: "unix:///test/rex.sock", hostID: testHost, session: testSession}
}

func TestReviewStartsInAnOwnedShellTab(t *testing.T) {
	client := testClient(t)
	gitDir := t.TempDir()
	path := filepath.Join(t.TempDir(), "checkout with spaces")
	own := ownership{Host: testHost, Endpoint: client.endpoint, Path: path, Window: testWindow, Shell: testShell}
	if err := writeOwnership(gitDir, own); err != nil {
		t.Fatal(err)
	}
	result, err := client.Open(gitDir, path, "label", false, []string{"review-tool", "literal arg"})
	if err != nil || result.Reused || result.RexWindowID != testWindow || result.RexBlockID != testReview {
		t.Fatalf("start reviewer: %#v, %v", result, err)
	}
	own, err = readOwnership(gitDir)
	if err != nil || own.Review != testReview || own.Shell != testShell {
		t.Fatalf("persist reviewer: %#v, %v", own, err)
	}
	var blocks map[string][]block
	if err := json.Unmarshal([]byte(os.Getenv("REX_BLOCKS")), &blocks); err != nil {
		t.Fatal(err)
	}
	blocks["blocks"] = append(blocks["blocks"], block{ID: testReview, Window: testWindow, Host: testHost, Creator: terminalCreator})
	reply, err := json.Marshal(blocks)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("REX_BLOCKS", string(reply))
	result, err = client.Open(gitDir, path, "label", true, []string{"review-tool"})
	if err != nil || !result.Reused || result.RexBlockID != testReview {
		t.Fatalf("reuse reviewer: %#v, %v", result, err)
	}
	log, err := os.ReadFile(os.Getenv("REX_LOG"))
	if err != nil {
		t.Fatal(err)
	}
	calls := string(log)
	if strings.Count(calls, "session.new_split") != 1 || strings.Contains(calls, "session.new_window") ||
		!strings.Contains(calls, `"command":["review-tool","literal arg"]`) ||
		!strings.Contains(calls, `"cwd":"`+path+`"`) || !strings.Contains(calls, `"focus":false`) ||
		!strings.Contains(calls, "session.focus_window") {
		t.Fatalf("unexpected Rex requests:\n%s", calls)
	}
}

func TestOwnedTabMovedOrStale(t *testing.T) {
	client := testClient(t)
	gitDir := t.TempDir()
	path := t.TempDir()
	own := ownership{Host: testHost, Endpoint: client.endpoint, Path: path, Window: testWindow, Shell: testShell}
	if err := writeOwnership(gitDir, own); err != nil {
		t.Fatal(err)
	}
	t.Setenv("REX_WINDOWS", `{"session_id":"`+testSession+`","windows":[]}`)
	if closeTab, err := client.PrepareClose(gitDir); closeTab != nil || err == nil || !strings.Contains(err.Error(), "another session") {
		t.Fatalf("moved tab: close available=%t, %v", closeTab != nil, err)
	}
	t.Setenv("REX_ALL_WINDOWS", "")
	if closeTab, err := client.PrepareClose(gitDir); closeTab != nil || err != nil {
		t.Fatalf("stale tab: close available=%t, %v", closeTab != nil, err)
	}
	client.endpoint = "unix:///other/server.sock"
	if closeTab, err := client.PrepareClose(gitDir); closeTab != nil || err == nil || !strings.Contains(err.Error(), "another Rex server") {
		t.Fatalf("other server: close available=%t, %v", closeTab != nil, err)
	}
}

func TestUnconfirmedReviewDoesNotLaunchAgain(t *testing.T) {
	client := testClient(t)
	gitDir := t.TempDir()
	path := t.TempDir()
	own := ownership{Host: testHost, Endpoint: client.endpoint, Path: path, Window: testWindow, Shell: testShell}
	if err := writeOwnership(gitDir, own); err != nil {
		t.Fatal(err)
	}
	t.Setenv("REX_SPLIT", "")
	if _, err := client.Open(gitDir, path, "label", false, []string{"review-tool"}); err == nil {
		t.Fatal("expected an error when Rex did not return the new review ID")
	}
	t.Setenv("REX_SPLIT", `{"block_ids":["`+testReview+`"]}`)
	if _, err := client.Open(gitDir, path, "label", false, []string{"review-tool"}); err == nil || !strings.Contains(err.Error(), "pending operation") {
		t.Fatalf("expected pending creation to block a second reviewer, got %v", err)
	}
	log, err := os.ReadFile(os.Getenv("REX_LOG"))
	if err != nil {
		t.Fatal(err)
	}
	var requests []string
	for _, line := range strings.Split(string(log), "\n") {
		if strings.Contains(line, "session.new_split") {
			requests = append(requests, line)
		}
	}
	if len(requests) != 2 || requests[0] != requests[1] {
		t.Fatalf("expected one retry with the same idempotency key, got %v", requests)
	}
}

func TestOpenRestoresTheShellInAnOwnedTab(t *testing.T) {
	client := testClient(t)
	gitDir := t.TempDir()
	path := t.TempDir()
	own := ownership{Host: testHost, Endpoint: client.endpoint, Path: path, Window: testWindow, Shell: testShell}
	if err := writeOwnership(gitDir, own); err != nil {
		t.Fatal(err)
	}
	t.Setenv("REX_BLOCKS", `{"blocks":[]}`)
	result, err := client.Open(gitDir, path, "label", false, nil)
	if err != nil || result.RexWindowID != testWindow || result.RexBlockID != testReview {
		t.Fatalf("restore shell: %#v, %v", result, err)
	}
}

func TestMissingTabPreservesMovedReviewer(t *testing.T) {
	client := testClient(t)
	gitDir, path := t.TempDir(), t.TempDir()
	own := ownership{Host: testHost, Endpoint: client.endpoint, Path: path, Window: testWindow, Shell: testShell, Review: testReview}
	if err := writeOwnership(gitDir, own); err != nil {
		t.Fatal(err)
	}
	t.Setenv("REX_WINDOWS", `{"session_id":"`+testSession+`","windows":[]}`)
	t.Setenv("REX_ALL_WINDOWS", "")
	t.Setenv("REX_ALL_BLOCKS", testReview)
	for _, command := range [][]string{nil, {"review-tool"}} {
		if _, err := client.Open(gitDir, path, "label", false, command); err == nil || !strings.Contains(err.Error(), "outside its HWT tab") {
			t.Fatalf("open with moved reviewer: %v", err)
		}
	}
	if saved, err := readOwnership(gitDir); err != nil || saved != own {
		t.Fatalf("changed ownership: %#v, %v", saved, err)
	}
}
