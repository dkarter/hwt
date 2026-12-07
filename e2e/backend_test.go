package e2e

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestWT020_GitBackendLifecycleWithoutHerdr(t *testing.T) {
	s := newSandbox(t)
	repo := s.repo()
	mustWrite(t, filepath.Join(repo, ".herdr-worktree.yaml"), `
worktree_naming: basename
files:
  copy: [local.txt]
post_create:
  - 'test -f local.txt && printf ready > setup.txt'
review_command: [review-tool]
`, 0o600)
	mustWrite(t, filepath.Join(repo, "local.txt"), "copied\n", 0o600)
	s.tool("review-tool", `test -f setup.txt; printf 'reviewed: %s\n' "$1"`)
	first := decode(t, s.run(repo, "create", "topic/first", "--json"))
	path := first["path"].(string)
	want, err := filepath.EvalSymlinks(filepath.Join(s.home, ".herdr", "worktrees", "repo", "first"))
	if err != nil || path != want {
		t.Fatalf("worktree path = %s, want %s", path, want)
	}
	if first["workspace_id"] != "" || first["pane_id"] != "" || mustRead(t, filepath.Join(path, "setup.txt")) != "ready" {
		t.Fatalf("unexpected standalone create result: %#v", first)
	}
	list := decode(t, s.run(path, "list"))["result"].(map[string]any)
	if len(list["worktrees"].([]any)) != 2 {
		t.Fatalf("expected primary and linked worktrees: %#v", list)
	}
	reused := decode(t, s.run(repo, "create", "topic/first", "--reuse", "--json"))
	if reused["path"] != path || reused["reused_worktree"] != true {
		t.Fatalf("unexpected reuse result: %#v", reused)
	}
	if _, stderr, err := s.command(repo, "remove", "--cwd", path); err == nil || !strings.Contains(stderr, "uncommitted or untracked") {
		t.Fatalf("expected dirty worktree guard: %v: %s", err, stderr)
	}
	s.run(repo, "remove", "--cwd", path, "--force")
	s.run(repo, "checkout", "topic/first")
	out, stderr, err := s.command(repo, "review", "topic/first", "--reuse", "--json", "--", "literal; $HOME")
	if err != nil {
		t.Fatalf("review failed: %v: %s", err, stderr)
	}
	if decode(t, out)["review_command"].(map[string]any)["status"] != "completed" || !strings.Contains(stderr, "reviewed: literal; $HOME") {
		t.Fatalf("unexpected review output: %s stderr: %s", out, stderr)
	}
}

func TestWT021_NativeBackendOpensAfterSetupAndClosesOnRemove(t *testing.T) {
	s := newSandbox(t)
	repo := s.repo()
	path := filepath.Join(s.root, "native")
	mustWrite(t, filepath.Join(repo, ".herdr-worktree.yaml"), "post_create: ['printf ready > setup.txt']\n", 0o600)
	layout := filepath.Join(s.root, "native-layout")
	s.env = append(s.env, "HC_TERMINAL_ID=caller", "HWT_TEST_NATIVE_PATH="+path, "HWT_TEST_NATIVE_LAYOUT="+layout)
	s.tool("herdr-app", `
case "$1 ${2:-}" in
  'ls ')
    if [ -f "$HWT_TEST_NATIVE_LAYOUT" ]; then
      /bin/cat "$HWT_TEST_NATIVE_LAYOUT"
    else
      printf '{"spaces":[{"id":"source","tabs":[{"terminals":[{"terminal":"caller"}]}]}]}\n'
    fi ;;
  'do space.new')
    test -f "$HWT_TEST_NATIVE_PATH/setup.txt"
    printf '{"spaces":[{"id":"source","tabs":[{"terminals":[{"terminal":"caller"}]}]},{"id":"s1","folder":"%s","tabs":[{"terminals":[{"terminal":"t1","pane":"p1"}]}]}]}\n' "$HWT_TEST_NATIVE_PATH" > "$HWT_TEST_NATIVE_LAYOUT"
    printf '{"space":"s1","tab":"tb1","terminal":"t1"}\n' ;;
  'do space.close')
    test ! -d "$HWT_TEST_NATIVE_PATH"
    printf '%s' "$3" > "$HWT_TEST_NATIVE_LAYOUT"
    printf '{}\n' ;;
  *) exit 1 ;;
esac
`)
	created := decode(t, s.run(repo, "create", "native-test", "--path", path, "--json"))
	if created["workspace_id"] != "s1" || created["pane_id"] != "p1" || created["terminal_id"] != "t1" {
		t.Fatalf("unexpected Native session: %#v", created)
	}
	reused := decode(t, s.run(repo, "create", "native-test", "--reuse", "--json"))
	if reused["reused_workspace"] != true {
		t.Fatalf("Native space was not reused: %#v", reused)
	}
	s.run(repo, "remove", "--cwd", path, "--force")
	if closed := decode(t, mustRead(t, layout)); closed["id"] != "s1" || closed["confirmed"] != true {
		t.Fatalf("unexpected Native close: %#v", closed)
	}
}
