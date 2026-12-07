package e2e

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWT020_GitCheckoutHookFailureAllowsCreateRetry(t *testing.T) {
	s := newSandbox(t)
	repo := s.repo()
	path := filepath.Join(s.root, "retry")
	other := s.linked(repo, "other")
	mustWrite(t, filepath.Join(repo, "packages", "README"), "package\n", 0o600)
	s.git(repo, "add", "packages/README")
	s.git(repo, "commit", "-m", "add package fixture")
	mustWrite(t, filepath.Join(repo, ".herdr-worktree.yaml"), "post_create: ['printf ready > setup.txt']\n", 0o600)
	hook := filepath.Join(repo, ".git", "hooks", "post-checkout")
	mustWrite(t, hook, "#!/bin/sh\nprintf 'checkout hook failed\\n' >&2\nexit 1\n", 0o700)
	if _, _, err := s.command(repo, "create", "retry", "--path", other); err == nil {
		t.Fatal("create succeeded at an occupied worktree path")
	}
	if branch := s.git(other, "branch", "--show-current"); branch != "other" {
		t.Fatalf("occupied worktree branch = %q, want other", branch)
	}
	if _, stderr, err := s.command(repo, "create", "retry", "--path", path); err == nil || !strings.Contains(stderr, "checkout hook failed") {
		t.Fatalf("expected checkout hook failure: %v: %s", err, stderr)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("failed checkout still exists: %v", err)
	}
	if strings.Contains(s.git(repo, "worktree", "list", "--porcelain"), "refs/heads/retry") {
		t.Fatal("failed checkout is still registered")
	}
	mustWrite(t, hook, `#!/bin/sh
set -eu
test -f README
test "$(git -C packages rev-parse --show-toplevel)" = "$(pwd -P)"
test "$3" = 1
test "$2" = "$(git rev-parse HEAD)"
case "$1" in ''|*[!0]*) exit 1;; esac
test "${#1}" = "${#2}"
printf hook-ran > checkout-hook.txt
`, 0o700)
	s.run(repo, "create", "retry", "--path", path)
	if mustRead(t, filepath.Join(path, "checkout-hook.txt")) != "hook-ran" || mustRead(t, filepath.Join(path, "setup.txt")) != "ready" {
		t.Fatal("retry did not run the checkout and setup hooks")
	}
}

func TestWT020_TicketCheckoutHookFailurePreservesChangedBranch(t *testing.T) {
	for _, changed := range []bool{false, true} {
		name := "unchanged branch can be retried"
		if changed {
			name = "changed branch is kept"
		}
		t.Run(name, func(t *testing.T) {
			s := newSandbox(t)
			repo := s.repo()
			base := s.git(repo, "rev-parse", "HEAD")
			s.git(repo, "commit", "--allow-empty", "-m", "later commit")
			later := s.git(repo, "rev-parse", "HEAD")
			path := filepath.Join(s.root, "ticket")
			s.tool("ticket-branch", `printf '%s\n' '{"branchName":"ticket"}'`)
			mustWrite(t, filepath.Join(repo, ".herdr-worktree.yaml"), `
ticket_commands:
  default:
    command: [ticket-branch]
    output:
      branch: branchName
`, 0o600)
			hook := filepath.Join(repo, ".git", "hooks", "post-checkout")
			script := "#!/bin/sh\nset -e\n"
			if changed {
				script += "git update-ref HEAD refs/heads/main\n"
			} else {
				marker := filepath.Join(s.root, "branch-rollback")
				s.env = append(s.env, "HWT_TEST_BRANCH_ROLLBACK="+marker)
				mustWrite(t, filepath.Join(repo, ".git", "hooks", "reference-transaction"), `#!/bin/sh
test "$1" = prepared || exit 0
while read -r old new ref; do
  test "$ref" = refs/heads/ticket || continue
  case "$new" in ''|*[!0]*) continue;; esac
  case "$(git worktree list --porcelain)" in
    *'branch refs/heads/ticket'*) printf registered > "$HWT_TEST_BRANCH_ROLLBACK" ;;
    *) exit 1 ;;
  esac
done
`, 0o700)
			}
			mustWrite(t, hook, script+"exit 1\n", 0o700)
			if _, _, err := s.command(repo, "create", "--ticket", "--base", base, "--path", path); err == nil {
				t.Fatal("expected checkout hook failure")
			}
			if changed {
				if got := s.git(repo, "rev-parse", "refs/heads/ticket"); got != later {
					t.Fatalf("ticket branch = %s, want %s", got, later)
				}
				return
			}
			if got := mustRead(t, filepath.Join(s.root, "branch-rollback")); got != "registered" {
				t.Fatalf("branch rollback marker = %q", got)
			}
			mustWrite(t, hook, "#!/bin/sh\nexit 0\n", 0o700)
			s.run(repo, "create", "--ticket", "--base", base, "--path", path)
			if got := s.git(path, "rev-parse", "HEAD"); got != base {
				t.Fatalf("retried checkout = %s, want %s", got, base)
			}
		})
	}
}

func TestWT020_TicketCanRetryAfterGitFilterFailure(t *testing.T) {
	s := newSandbox(t)
	repo := s.repo()
	path := filepath.Join(s.root, "ticket")
	s.tool("ticket-branch", `printf '%s\n' '{"branchName":"ticket"}'`)
	mustWrite(t, filepath.Join(repo, ".herdr-worktree.yaml"), `
ticket_commands:
  default:
    command: [ticket-branch]
    output:
      branch: branchName
`, 0o600)
	mustWrite(t, filepath.Join(repo, ".gitattributes"), "README filter=hwt-test\n", 0o600)
	s.git(repo, "add", ".gitattributes")
	s.git(repo, "commit", "-m", "add filter fixture")
	s.git(repo, "config", "filter.hwt-test.smudge", "/usr/bin/false")
	s.git(repo, "config", "filter.hwt-test.required", "true")
	if _, stderr, err := s.command(repo, "create", "--ticket", "--path", path); err == nil || !strings.Contains(stderr, "smudge filter") {
		t.Fatalf("expected smudge filter failure: %v: %s", err, stderr)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("failed checkout still exists: %v", err)
	}
	s.git(repo, "config", "filter.hwt-test.smudge", "/bin/cat")
	s.run(repo, "create", "--ticket", "--path", path)
	if got := mustRead(t, filepath.Join(path, "README")); got != "initial\n" {
		t.Fatalf("retried checkout content = %q", got)
	}
}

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
