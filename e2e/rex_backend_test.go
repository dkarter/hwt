package e2e

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestWT022_RexAutoDetectionAndOverrides(t *testing.T) {
	const host = "00000000-0000-0000-0000-000000000001"
	const session = "session:00000000-0000-0000-0000-000000000002"
	const caller = "block:00000000-0000-0000-0000-000000000003"
	const app = "client:00000000-0000-0000-0000-000000000004"
	const window = "window:00000000-0000-0000-0000-000000000005"
	const shell = "block:00000000-0000-0000-0000-000000000006"

	s := newSandbox(t)
	repo := s.repo()
	log := filepath.Join(s.root, "rex.log")
	s.env = append(s.env, "REX_BLOCK="+caller, "TEST_REX_LOG="+log, "HC_TERMINAL_ID=inherited")
	s.tool("rex", `
printf '%s\n' "$*" >> "$TEST_REX_LOG"
case "$*" in
  *"whoami --json")
    if [ -n "${TEST_REX_OFFLINE:-}" ]; then printf 'server unavailable\n' >&2; exit 1; fi
    printf '%s\n' '{"endpoint":"unix:///test/rex.sock","host_id":"`+host+`","session_id":"`+session+`","block_id":"`+caller+`"}'
    ;;
  *"block ls"*)
    printf '%s\n' '{"blocks":[{"block_id":"`+caller+`","owner":"`+app+`","host_id":"`+host+`","creator_name":"com.superlogical.terminal"},{"block_id":"`+shell+`","window_id":"`+window+`","host_id":"`+host+`","creator_name":"com.superlogical.terminal"}]}'
    ;;
  *"session.new_window"*)
    printf '%s\n' '{"window_id":"`+window+`","block_ids":["`+shell+`"]}'
    ;;
  *"window ls"*)
    if [ -n "${TEST_REX_CLOSED:-}" ]; then
      printf '%s\n' '{"session_id":"`+session+`","windows":[]}'
    else
      printf '%s\n' '{"session_id":"`+session+`","windows":[{"window_id":"`+window+`"}]}'
    fi
    ;;
  *"session.focus_window"*) printf '{}\n' ;;
  *"--client `+app+` do session.select session_id=`+session+` window_id=`+window+`"*) printf 'null\n' ;;
  *) exit 1 ;;
esac
`)
	checkout := filepath.Join(s.root, "rex-work")
	if result := s.run(repo, "create", "rex-work", "--path", checkout, "--json"); !strings.Contains(result, window) {
		t.Fatalf("auto create did not select Rex: %s", result)
	}
	if calls := mustRead(t, log); strings.Contains(calls, "session.select") {
		t.Fatalf("unfocused create contacted the app: %s", calls)
	}
	if result := s.run(repo, "list"); !strings.Contains(result, window) || !strings.Contains(result, shell) {
		t.Fatalf("list did not report the tracked Rex tab: %s", result)
	}
	if result := s.run(repo, "open", "--cwd", checkout, "--focus", "--json"); !strings.Contains(result, window) {
		t.Fatalf("auto open did not reuse the tab: %s", result)
	}
	if calls := mustRead(t, log); !strings.Contains(calls, "--client "+app+" do session.select") ||
		strings.Count(calls, "session.new_window") != 1 {
		t.Fatalf("expected reuse to focus only the calling app: %s", calls)
	}
	s.env = append(s.env, "TEST_REX_CLOSED=1")
	if result := s.run(repo, "list"); strings.Contains(result, window) {
		t.Fatalf("list included a closed Rex tab: %s", result)
	}
	before := mustRead(t, log)
	result := s.run(repo, "--backend", "git", "list")
	if strings.Contains(result, window) || mustRead(t, log) != before {
		t.Fatalf("Git override consulted Rex: %s", result)
	}
	s.env = append(s.env, "REX_BLOCK=block:00000000-0000-0000-0000-000000000099", "HC_TERMINAL_ID=")
	if result := s.run(repo, "list"); strings.Contains(result, window) {
		t.Fatalf("an inherited stale block selected Rex: %s", result)
	}
	if _, _, err := s.command(repo, "--backend", "rex", "list"); err == nil {
		t.Fatal("explicit Rex accepted a stale block")
	}
	s.env = append(s.env, "TEST_REX_OFFLINE=1")
	if result := s.run(repo, "list"); strings.Contains(result, window) {
		t.Fatalf("an unavailable Rex server prevented Git fallback: %s", result)
	}
	if _, stderr, err := s.command(repo, "--backend", "rex", "list"); err == nil || !strings.Contains(stderr, "server unavailable") {
		t.Fatalf("explicit Rex did not report the connection failure: %v: %s", err, stderr)
	}
}
