package tmux

import (
	"bytes"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

// Session represents a tmux session.
type Session struct {
	Name string
}

// Window represents a tmux window.
type Window struct {
	Index int    `json:"index"`
	Name  string `json:"name"`
	Path  string `json:"path,omitempty"`
}

// CurrentSessionName returns the session attached to the current tmux client.
func CurrentSessionName() (string, error) {
	cmd := exec.Command("tmux", "-f", "/dev/null", "display-message", "-p", "#{session_name}")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return "", fmt.Errorf("tmux display-message failed: %s", msg)
	}
	name := strings.TrimSpace(stdout.String())
	if name == "" {
		return "", fmt.Errorf("tmux returned an empty session name")
	}
	return name, nil
}

// ListSessions returns all existing tmux sessions.
// Returns empty slice if no server is running.
func ListSessions() ([]Session, error) {
	cmd := exec.Command("tmux", "-f", "/dev/null", "list-sessions", "-F", "#{session_name}")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		// Check if this is a "no server running" error
		if IsNoServerError(err) {
			return nil, err
		}
		return nil, err
	}

	output := strings.TrimSpace(stdout.String())
	if output == "" {
		return nil, nil
	}

	lines := strings.Split(output, "\n")
	sessions := make([]Session, 0, len(lines))
	for _, line := range lines {
		name := strings.TrimSpace(line)
		if name != "" {
			sessions = append(sessions, Session{Name: name})
		}
	}

	return sessions, nil
}

// ListWindows returns all windows for a session.
// Returns empty slice if session doesn't exist or on error.
func ListWindows(sessionName string) ([]Window, error) {
	cmd := exec.Command("tmux", "-f", "/dev/null", "list-windows",
		"-t", "="+sessionName+":",
		"-F", "#{window_index}|#{window_name}|#{pane_current_path}")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return nil, err
	}

	output := strings.TrimSpace(stdout.String())
	if output == "" {
		return nil, nil
	}

	lines := strings.Split(output, "\n")
	windows := make([]Window, 0, len(lines))
	for _, line := range lines {
		parts := strings.SplitN(line, "|", 3)
		if len(parts) < 2 {
			continue
		}
		idx, _ := strconv.Atoi(parts[0])
		w := Window{
			Index: idx,
			Name:  parts[1],
		}
		if len(parts) == 3 {
			w.Path = parts[2]
		}
		windows = append(windows, w)
	}

	return windows, nil
}

// GetSessionPath returns the directory the session was created in.
func GetSessionPath(sessionName string) (string, error) {
	cmd := exec.Command("tmux", "-f", "/dev/null", "display-message", "-p", "-t", "="+sessionName+":", "#{session_path}")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("failed to read session path: %s", strings.TrimSpace(stderr.String()))
	}
	path := strings.TrimSpace(stdout.String())
	if path == "" {
		return "", fmt.Errorf("session path not available")
	}
	return path, nil
}

// IsNoServerError checks if the error indicates no tmux server is running.
func IsNoServerError(err error) bool {
	if err == nil {
		return false
	}
	// tmux returns exit code 1 when no server is running
	if exitErr, ok := err.(*exec.ExitError); ok {
		return exitErr.ExitCode() == 1
	}
	return false
}
