package main

import (
	"path/filepath"
	"testing"
)

func TestParseArgs(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		args        []string
		expectKind  commandKind
		path        string
		sessionName string
		wantErr     bool
	}{
		{"no args", nil, commandSelector, "", "", false},
		{"version", []string{"--version"}, commandVersion, "", "", false},
		{"help", []string{"--help"}, commandHelp, "", "", false},
		{"history", []string{"--log"}, commandHistory, "", "", false},
		{"kill current", []string{"--kill"}, commandKill, "", "", false},
		{"kill named", []string{"--kill", "--name", "api"}, commandKill, "", "api", false},
		{"kill named equals", []string{"--kill", "--name=api"}, commandKill, "", "api", false},
		{"create", []string{"proj"}, commandCreate, "proj", "", false},
		{"create name", []string{"proj", "--name", "custom"}, commandCreate, "proj", "custom", false},
		{"create name equals", []string{"proj", "--name=nice"}, commandCreate, "proj", "nice", false},
		{"history extra", []string{"--log", "foo"}, 0, "", "", true},
		{"unknown flag", []string{"proj", "--foo"}, 0, "", "", true},
		{"name missing value", []string{"proj", "--name"}, 0, "", "", true},
		{"kill name missing value", []string{"--kill", "--name"}, 0, "", "", true},
		{"kill name followed by option", []string{"--kill", "--name", "--help"}, 0, "", "", true},
		{"kill name empty", []string{"--kill", "--name="}, 0, "", "", true},
		{"kill duplicate name", []string{"--kill", "--name", "api", "--name=web"}, 0, "", "", true},
		{"kill path rejected", []string{"--kill", "api"}, 0, "", "", true},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			cmd, err := parseArgs(tt.args)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if cmd.kind != tt.expectKind {
				t.Fatalf("kind mismatch: got %v want %v", cmd.kind, tt.expectKind)
			}
			if cmd.path != tt.path {
				t.Fatalf("path mismatch: got %q want %q", cmd.path, tt.path)
			}
			if cmd.sessionName != tt.sessionName {
				t.Fatalf("session name mismatch: got %q want %q", cmd.sessionName, tt.sessionName)
			}
		})
	}
}

func TestKillSessionRequiresNameOutsideTmux(t *testing.T) {
	t.Setenv("TMUX", "")

	err := killSession("")
	if err == nil || err.Error() != "--kill requires --name when run outside tmux" {
		t.Fatalf("got error %v", err)
	}
}

func TestOwnerRepoSessionName(t *testing.T) {
	t.Parallel()

	cases := []struct {
		in   string
		name string
		ok   bool
	}{
		{in: "savvyai/pr", name: "savvyai-pr", ok: true},
		{in: "foo/bar", name: "foo-bar", ok: true},
		{in: "foo_bar/baz.qux", name: "foo_bar-baz.qux", ok: true},

		{in: "", ok: false},
		{in: "/foo/bar", ok: false},
		{in: "~/foo/bar", ok: false},
		{in: "./foo/bar", ok: false},
		{in: "../foo/bar", ok: false},
		{in: "foo/bar/", ok: false},
		{in: "foo//bar", ok: false},
		{in: "foo/bar/baz", ok: false},
		{in: "foo/..", ok: false},
		{in: "foo/.", ok: false},
		{in: "foo/ba r", ok: false},
		{in: "foo/bar\\baz", ok: false},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.in, func(t *testing.T) {
			t.Parallel()
			got, ok := ownerRepoSessionName(tc.in)
			if ok != tc.ok {
				t.Fatalf("ok=%v, want %v (name=%q)", ok, tc.ok, got)
			}
			if got != tc.name {
				t.Fatalf("name=%q, want %q", got, tc.name)
			}
		})
	}
}

func TestInferSessionName(t *testing.T) {
	t.Parallel()

	resolved := filepath.Join(string(filepath.Separator), "tmp", "pr")
	if got := inferSessionName("savvyai/pr", resolved); got != "savvyai-pr" {
		t.Fatalf("got %q, want %q", got, "savvyai-pr")
	}
	if got := inferSessionName("./savvyai/pr", resolved); got != filepath.Base(resolved) {
		t.Fatalf("got %q, want %q", got, filepath.Base(resolved))
	}
}
