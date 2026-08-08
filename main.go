package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/wilmoore/p/internal/clierr"
	"github.com/wilmoore/p/internal/history"
	"github.com/wilmoore/p/internal/i18n"
	"github.com/wilmoore/p/internal/tmux"
	"github.com/wilmoore/p/internal/ui"
)

// Version is set at build time via -ldflags "-X main.Version=vX.Y.Z"
var Version = "0.5.0"

const usage = `p - minimal tmux session switcher

Usage:
  p                          Show interactive session selector
  p <path>                   Create new session in directory (use . for current directory)
  p <path> --name <custom>   Create session with a custom name
  p --log                    Browse session history ledger
  p --kill                   Kill the current session (inside tmux)
  p --kill --name <session>  Kill a specific session
  p --snapshot               Save current sessions state for later restore
  p --restore                Restore sessions from last snapshot
  p --version                Show version information
  p --help                   Show this help message

Navigation:
  Type           Filter sessions by name
  Arrow keys     Navigate up/down
  Enter          Attach to selected session
  Esc/Ctrl+C     Cancel

Examples:
  p              Select from existing sessions
  p .            Create session in current directory
  p ~/projects   Create session in ~/projects
  p savvyai/pr   Create session named "savvyai-pr"
  p ./revenue --name savvy-revenue
  p --log        Inspect or relaunch recent sessions
  p --kill       Kill the current tmux session
  p --kill --name api-server
`

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, clierr.Format(err))
		os.Exit(1)
	}
}

func run() error {
	cmd, err := parseArgs(os.Args[1:])
	if err != nil {
		return err
	}

	switch cmd.kind {
	case commandVersion:
		fmt.Println(Version)
		return nil
	case commandHelp:
		fmt.Print(usage)
		return nil
	case commandHistory:
		return showHistory()
	case commandKill:
		return killSession(cmd.sessionName)
	case commandSnapshot:
		return snapshotCurrentState()
	case commandRestore:
		return restoreFromSnapshot()
	case commandCreate:
		return createSessionFromPath(cmd.path, cmd.sessionName)
	case commandSelector:
		return showSessionSelector()
	default:
		return fmt.Errorf("unknown command")
	}
}

func killSession(sessionName string) error {
	if sessionName == "" {
		if os.Getenv("TMUX") == "" {
			return errors.New("--kill requires --name when run outside tmux")
		}
		var err error
		sessionName, err = tmux.CurrentSessionName()
		if err != nil {
			return fmt.Errorf("failed to determine current tmux session: %w", err)
		}
	}
	return tmux.KillSession(sessionName)
}

func showSessionSelector() error {
	sessions, err := tmux.ListSessions()
	if err != nil && !tmux.IsNoServerError(err) {
		return fmt.Errorf("failed to list tmux sessions: %w", err)
	}

	if len(sessions) == 0 {
		return fmt.Errorf(i18n.ErrNoTmuxSessionsAvailable)
	}

	choice, err := ui.ShowSelector(sessions)
	if err != nil {
		return err
	}
	if choice == nil {
		return nil
	}
	return attachAndLog(choice.Name, history.ActionAttach)
}

func showHistory() error {
	entries, err := history.List(200)
	if err != nil {
		return err
	}
	if len(entries) == 0 {
		fmt.Println(i18n.MsgNoSessionHistoryYet)
		return nil
	}
	choice, err := ui.ShowHistory(entries)
	if err != nil {
		return err
	}
	if choice == nil {
		return nil
	}
	if choice.TargetDir == "" {
		return fmt.Errorf(i18n.ErrHistoryMissingTargetDir)
	}
	return createSessionFromPath(choice.TargetDir, choice.SessionName)
}

func snapshotCurrentState() error {
	sessions, err := tmux.ListSessions()
	if err != nil {
		if tmux.IsNoServerError(err) {
			fmt.Println("No tmux server running - nothing to snapshot")
			return nil
		}
		return err
	}

	if len(sessions) == 0 {
		fmt.Println("No sessions to snapshot")
		return nil
	}

	var snapshots []history.SessionSnapshot
	for _, s := range sessions {
		// Get session path
		path, err := tmux.GetSessionPath(s.Name)
		if err != nil {
			path = ""
		}

		// Get windows
		var windows []history.Window
		if tmuxWindows, err := tmux.ListWindows(s.Name); err == nil {
			windows = make([]history.Window, len(tmuxWindows))
			for i, w := range tmuxWindows {
				windows[i] = history.Window{
					Index: w.Index,
					Name:  w.Name,
					Path:  w.Path,
				}
			}
		}

		snapshots = append(snapshots, history.SessionSnapshot{
			Name:    s.Name,
			Path:    path,
			Windows: windows,
		})
	}

	snapshot := history.Snapshot{
		Timestamp: time.Now(),
		Sessions:  snapshots,
	}

	if err := history.SaveSnapshot(snapshot); err != nil {
		return err
	}

	fmt.Printf("Snapshot saved: %d session(s)\n", len(snapshots))
	for _, s := range snapshots {
		windowInfo := ""
		if len(s.Windows) > 0 {
			names := make([]string, len(s.Windows))
			for i, w := range s.Windows {
				names[i] = w.Name
			}
			windowInfo = fmt.Sprintf(" [%s]", strings.Join(names, ", "))
		}
		fmt.Printf("  • %s%s\n", s.Name, windowInfo)
	}
	return nil
}

func restoreFromSnapshot() error {
	snapshot, err := history.LoadSnapshot()
	if err != nil {
		return err
	}
	if snapshot == nil {
		fmt.Println("No snapshot found. Use 'p --snapshot' to save current state.")
		return nil
	}

	// Get currently running sessions
	existingSessions := make(map[string]bool)
	if sessions, err := tmux.ListSessions(); err == nil {
		for _, s := range sessions {
			existingSessions[s.Name] = true
		}
	}

	var toRestore []history.SessionSnapshot
	for _, s := range snapshot.Sessions {
		// Skip if session already exists
		if existingSessions[s.Name] {
			continue
		}

		// Skip if directory doesn't exist
		if s.Path == "" {
			continue
		}
		if info, err := os.Stat(s.Path); err != nil || !info.IsDir() {
			continue
		}

		toRestore = append(toRestore, s)
	}

	if len(toRestore) == 0 {
		fmt.Printf("No sessions to restore (snapshot from %s)\n", snapshot.Timestamp.Format("2006-01-02 15:04:05"))
		fmt.Println("All sessions already running or directories missing.")
		return nil
	}

	// Restore each session
	fmt.Printf("Restoring %d session(s) from snapshot (%s):\n", len(toRestore), snapshot.Timestamp.Format("2006-01-02 15:04:05"))
	for _, s := range toRestore {
		if err := restoreSessionFromSnapshot(s); err != nil {
			fmt.Fprintf(os.Stderr, "  ✗ %s: %v\n", s.Name, err)
			continue
		}
		windowInfo := ""
		if len(s.Windows) > 0 {
			names := make([]string, len(s.Windows))
			for i, w := range s.Windows {
				names[i] = w.Name
			}
			windowInfo = fmt.Sprintf(" [%s]", strings.Join(names, ", "))
		}
		fmt.Printf("  ✓ %s%s\n", s.Name, windowInfo)
	}

	fmt.Println("\nUse 'p' to select and attach to a restored session.")
	return nil
}

func restoreSessionFromSnapshot(s history.SessionSnapshot) error {
	// Create detached session
	args := []string{"-f", "/dev/null", "new-session", "-d", "-s", s.Name, "-c", s.Path}
	cmd := exec.Command("tmux", args...)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to create session: %w", err)
	}

	// Configure session (vi-mode, styling)
	tmux.ConfigureSession(s.Name)

	// Restore windows from saved state, or use defaults
	if len(s.Windows) > 0 {
		restoreWindows(s.Name, s.Path, s.Windows)
	} else {
		tmux.CreateDefaultWindows(s.Name, s.Path)
	}

	return nil
}

func restoreWindows(sessionName, defaultPath string, windows []history.Window) {
	if len(windows) == 0 {
		return
	}

	// Rename first window (already created with session)
	runTmuxSilent("rename-window", "-t", "="+sessionName+":0", windows[0].Name)

	// Create additional windows
	for i := 1; i < len(windows); i++ {
		w := windows[i]
		path := w.Path
		if path == "" {
			path = defaultPath
		}
		runTmuxSilent("new-window", "-t", "="+sessionName+":", "-c", path, "-n", w.Name)
	}

	// Select window 0
	runTmuxSilent("select-window", "-t", "="+sessionName+":0")
}

func runTmuxSilent(args ...string) {
	fullArgs := append([]string{"-f", "/dev/null"}, args...)
	cmd := exec.Command("tmux", fullArgs...)
	_ = cmd.Run()
}

// createSessionFromPath creates (or attaches to) a tmux session in the specified directory.
func createSessionFromPath(path, overrideName string) error {
	spec, err := buildSessionSpec(path, overrideName)
	if err != nil {
		return err
	}
	action, err := tmux.CreateSession(spec.sessionName, spec.workingDir)
	if err != nil {
		return err
	}
	logAction := history.ActionCreate
	if action == tmux.LaunchActionAttachExisting {
		logAction = history.ActionAttachExisting
	}
	logLaunch(logAction, spec.sessionName, spec.workingDir)
	return tmux.AttachToSession(spec.sessionName)
}

type sessionSpec struct {
	sessionName string
	workingDir  string
}

func buildSessionSpec(path, overrideName string) (*sessionSpec, error) {
	if path == "" {
		return nil, fmt.Errorf("path is required")
	}
	resolved, err := resolvePath(path)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(resolved)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("directory does not exist: %s", resolved)
		}
		return nil, fmt.Errorf("failed to stat path: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("not a directory: %s", resolved)
	}
	sessionName := overrideName
	if sessionName == "" {
		sessionName = inferSessionName(path, resolved)
	}
	// Sanitize to match tmux's character handling rules
	sessionName = tmux.SanitizeSessionName(sessionName)
	return &sessionSpec{sessionName: sessionName, workingDir: resolved}, nil
}

func inferSessionName(pathArg, resolvedAbsDir string) string {
	if name, ok := ownerRepoSessionName(pathArg); ok {
		return name
	}
	return filepath.Base(resolvedAbsDir)
}

// ownerRepoSessionName returns an inferred session name ("owner-repo") for path args
// that are exactly two clean relative segments ("owner/repo"). This is intentionally
// strict to avoid opportunistic or surprising name derivation.
func ownerRepoSessionName(pathArg string) (string, bool) {
	if pathArg == "" {
		return "", false
	}
	if strings.HasPrefix(pathArg, "/") || strings.HasPrefix(pathArg, "~") || strings.HasPrefix(pathArg, ".") {
		return "", false
	}
	if strings.Contains(pathArg, "\\") {
		return "", false
	}
	parts := strings.Split(pathArg, "/")
	if len(parts) != 2 {
		return "", false
	}
	owner := parts[0]
	repo := parts[1]
	if !isCleanOwnerRepoSegment(owner) || !isCleanOwnerRepoSegment(repo) {
		return "", false
	}
	return owner + "-" + repo, true
}

func isCleanOwnerRepoSegment(seg string) bool {
	if seg == "" || seg == "." || seg == ".." {
		return false
	}
	for i := 0; i < len(seg); i++ {
		b := seg[i]
		switch {
		case b >= 'a' && b <= 'z':
		case b >= 'A' && b <= 'Z':
		case b >= '0' && b <= '9':
		case b == '.' || b == '_' || b == '-':
		default:
			return false
		}
	}
	return true
}

func resolvePath(path string) (string, error) {
	switch {
	case path == ".":
		return os.Getwd()
	case strings.HasPrefix(path, "~"):
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("failed to get home directory: %w", err)
		}
		return filepath.Abs(filepath.Join(home, path[1:]))
	default:
		return filepath.Abs(path)
	}
}

func attachAndLog(sessionName string, action history.Action) error {
	targetDir, err := tmux.GetSessionPath(sessionName)
	if err != nil {
		targetDir = ""
	}
	logLaunch(action, sessionName, targetDir)
	return tmux.AttachToSession(sessionName)
}

func logLaunch(action history.Action, sessionName, targetDir string) {
	if sessionName == "" {
		return
	}
	invokeDir, _ := os.Getwd()
	if targetDir != "" {
		abs, err := filepath.Abs(targetDir)
		if err == nil {
			targetDir = abs
		}
	}

	entry := history.Entry{
		Timestamp:   time.Now(),
		Action:      action,
		SessionName: sessionName,
		InvokeDir:   invokeDir,
		TargetDir:   targetDir,
	}
	if err := history.Append(entry); err != nil {
		fmt.Fprintf(os.Stderr, i18n.WarnWriteHistoryFailedFmt, err)
	}
}

type commandKind int

const (
	commandSelector commandKind = iota
	commandCreate
	commandHistory
	commandKill
	commandSnapshot
	commandRestore
	commandVersion
	commandHelp
)

type command struct {
	kind        commandKind
	path        string
	sessionName string
}

func parseArgs(args []string) (*command, error) {
	if len(args) == 0 {
		return &command{kind: commandSelector}, nil
	}
	switch args[0] {
	case "--version", "-v":
		return &command{kind: commandVersion}, nil
	case "--help", "-h":
		return &command{kind: commandHelp}, nil
	case "--log":
		if len(args) > 1 {
			return nil, fmt.Errorf("--log cannot be combined with other arguments")
		}
		return &command{kind: commandHistory}, nil
	case "--kill":
		cmd := &command{kind: commandKill}
		nameSet := false
		for i := 1; i < len(args); i++ {
			arg := args[i]
			if strings.HasPrefix(arg, "--name=") {
				if nameSet {
					return nil, errors.New("--name cannot be specified more than once")
				}
				cmd.sessionName = strings.TrimPrefix(arg, "--name=")
				if cmd.sessionName == "" {
					return nil, errors.New("--name requires a value")
				}
				nameSet = true
				continue
			}
			if arg == "--name" {
				if nameSet {
					return nil, errors.New("--name cannot be specified more than once")
				}
				if i+1 >= len(args) || args[i+1] == "" || strings.HasPrefix(args[i+1], "--") {
					return nil, errors.New("--name requires a value")
				}
				cmd.sessionName = args[i+1]
				nameSet = true
				i++
				continue
			}
			return nil, fmt.Errorf("unknown option for --kill: %s", arg)
		}
		return cmd, nil
	case "--snapshot":
		if len(args) > 1 {
			return nil, fmt.Errorf("--snapshot cannot be combined with other arguments")
		}
		return &command{kind: commandSnapshot}, nil
	case "--restore":
		if len(args) > 1 {
			return nil, fmt.Errorf("--restore cannot be combined with other arguments")
		}
		return &command{kind: commandRestore}, nil
	}

	cmd := &command{kind: commandCreate, path: args[0]}
	for i := 1; i < len(args); i++ {
		arg := args[i]
		if strings.HasPrefix(arg, "--name=") {
			cmd.sessionName = strings.TrimPrefix(arg, "--name=")
			continue
		}
		if arg == "--name" {
			if i+1 >= len(args) {
				return nil, errors.New("--name requires a value")
			}
			cmd.sessionName = args[i+1]
			i++
			continue
		}
		return nil, fmt.Errorf("unknown option: %s", arg)
	}
	return cmd, nil
}
