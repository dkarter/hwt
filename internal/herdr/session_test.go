package herdr

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCoreIgnoresRemoteTerminalsWithMatchingPaths(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	hc := filepath.Join(dir, "hc")
	script := `#!/bin/sh
case "$1" in
  ls) printf '%s' '{"terminals":[{"address":"remote/t1"},{"address":"t2"}]}' ;;
  kill) test "$2" = t2 ;;
  *) exit 1 ;;
esac
`
	if err := os.WriteFile(hc, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	session, err := OpenCore(dir, nil)
	if err != nil || session.TerminalID != "t2" || !session.Reused {
		t.Fatalf("open = %#v, %v", session, err)
	}
	closeSession, err := PrepareCloseCore(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := closeSession(); err != nil {
		t.Fatal(err)
	}
}

func TestNativeReviewRecognizesStartupAndShellReturn(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	hc := filepath.Join(dir, "hc")
	if err := os.WriteFile(hc, []byte("#!/bin/sh\nprintf '%s' \"$HWT_TEST_TERMINAL\"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name       string
		foreground string
		running    bool
	}{
		{"login shell starting", `{"name":"zsh","pid":100,"argv":["zsh","-lic","wrapper","zsh","./review-script"]}`, true},
		{"review script running in interpreter", `{"name":"sh","pid":101,"argv":["sh","./review-script"]}`, true},
		{"interactive shell after reviewer exits", `{"name":"zsh","pid":100,"argv":["zsh","-li"]}`, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("HWT_TEST_TERMINAL", `{"state":"live","pid":100,"argv":["zsh","-lic","wrapper","zsh","./review-script"],"foreground":`+test.foreground+`}`)
			if got := nativeReviewRunning("t1", []string{"./review-script"}); got != test.running {
				t.Fatalf("running = %t, want %t", got, test.running)
			}
		})
	}
}
