package history

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

func TestSaveAndLoadSnapshot(t *testing.T) {
	stateDir := t.TempDir()
	t.Setenv("XDG_STATE_HOME", stateDir)

	snapshot := Snapshot{
		Timestamp: time.Now(),
		Sessions: []SessionSnapshot{
			{
				Name: "test-session",
				Path: "/tmp/test",
				Windows: []Window{
					{Index: 0, Name: "home", Path: "/tmp/test"},
					{Index: 1, Name: "cmd", Path: "/tmp/test"},
				},
			},
			{
				Name: "another-session",
				Path: "/tmp/another",
				Windows: []Window{
					{Index: 0, Name: "main", Path: "/tmp/another"},
				},
			},
		},
	}

	if err := SaveSnapshot(snapshot); err != nil {
		t.Fatalf("save snapshot failed: %v", err)
	}

	loaded, err := LoadSnapshot()
	if err != nil {
		t.Fatalf("load snapshot failed: %v", err)
	}
	if loaded == nil {
		t.Fatal("expected snapshot, got nil")
	}
	if len(loaded.Sessions) != 2 {
		t.Fatalf("expected 2 sessions, got %d", len(loaded.Sessions))
	}
	if loaded.Sessions[0].Name != "test-session" {
		t.Fatalf("expected test-session, got %s", loaded.Sessions[0].Name)
	}
	if len(loaded.Sessions[0].Windows) != 2 {
		t.Fatalf("expected 2 windows, got %d", len(loaded.Sessions[0].Windows))
	}
	if loaded.Sessions[0].Windows[0].Name != "home" {
		t.Fatalf("expected window name 'home', got %s", loaded.Sessions[0].Windows[0].Name)
	}
}

func TestLoadSnapshotNotFound(t *testing.T) {
	stateDir := t.TempDir()
	t.Setenv("XDG_STATE_HOME", stateDir)

	loaded, err := LoadSnapshot()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if loaded != nil {
		t.Fatal("expected nil snapshot when file doesn't exist")
	}
}

func TestAppendAndListTrimsOldEntries(t *testing.T) {
	logDir := t.TempDir()
	path := filepath.Join(logDir, "session-log.jsonl")
	t.Setenv("P_HISTORY_PATH", path)

	for i := 0; i < 210; i++ {
		entry := Entry{
			Timestamp:   time.Unix(int64(i), 0),
			Action:      ActionCreate,
			SessionName: "s" + strconv.Itoa(i),
			InvokeDir:   "/tmp",
			TargetDir:   "/tmp/project",
		}
		if err := Append(entry); err != nil {
			t.Fatalf("append failed: %v", err)
		}
	}

	entries, err := List(0)
	if err != nil {
		t.Fatalf("list failed: %v", err)
	}
	if len(entries) != 200 {
		t.Fatalf("expected 200 entries, got %d", len(entries))
	}
	if entries[0].SessionName != "s209" {
		t.Fatalf("expected newest entry first")
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat log: %v", err)
	}
	if info.Size() == 0 {
		t.Fatalf("log file should not be empty")
	}
}
