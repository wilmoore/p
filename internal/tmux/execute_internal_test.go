package tmux

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestKillSessionUsesExactTarget(t *testing.T) {
	binDir := t.TempDir()
	logPath := filepath.Join(t.TempDir(), "tmux-args")
	tmuxPath := filepath.Join(binDir, "tmux")
	script := "#!/bin/sh\nprintf '%s\\n' \"$*\" > \"$P_TEST_TMUX_LOG\"\n"
	if err := os.WriteFile(tmuxPath, []byte(script), 0o755); err != nil {
		t.Fatalf("write fake tmux: %v", err)
	}
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("P_TEST_TMUX_LOG", logPath)

	if err := KillSession("api.prod"); err != nil {
		t.Fatalf("KillSession: %v", err)
	}
	got, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatalf("read fake tmux args: %v", err)
	}
	if strings.TrimSpace(string(got)) != "-f /dev/null kill-session -t =api.prod:" {
		t.Fatalf("unexpected tmux args: %q", got)
	}
}

func TestCurrentSessionName(t *testing.T) {
	binDir := t.TempDir()
	tmuxPath := filepath.Join(binDir, "tmux")
	script := "#!/bin/sh\nprintf 'work-session\\n'\n"
	if err := os.WriteFile(tmuxPath, []byte(script), 0o755); err != nil {
		t.Fatalf("write fake tmux: %v", err)
	}
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))

	got, err := CurrentSessionName()
	if err != nil {
		t.Fatalf("CurrentSessionName: %v", err)
	}
	if got != "work-session" {
		t.Fatalf("got %q", got)
	}
}

func TestNormalizePathResolvesSymlinks(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "target")
	if err := os.Mkdir(target, 0o755); err != nil {
		t.Fatalf("mkdir target: %v", err)
	}
	link := filepath.Join(root, "link")
	if err := os.Symlink(target, link); err != nil {
		t.Fatalf("symlink: %v", err)
	}
	targetFP, err := fingerprintPath(target)
	if err != nil {
		t.Fatalf("fingerprint target: %v", err)
	}
	linkFP, err := fingerprintPath(link)
	if err != nil {
		t.Fatalf("fingerprint link: %v", err)
	}
	if !targetFP.canonicalOK || !linkFP.canonicalOK {
		t.Fatalf("expected canonical paths to resolve")
	}
	if targetFP.canonical != linkFP.canonical {
		t.Fatalf("paths differ: %q vs %q", targetFP.canonical, linkFP.canonical)
	}
}
