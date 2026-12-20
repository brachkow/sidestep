package sidestep

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"time"
)

const rexCommandTimeout = 5 * time.Second

// IsInsideRex reports whether sidestep runs in a Rex pane. Rex sets REX_BLOCK in every terminal it
// opens, and the rex CLI uses it to find the session that holds the pane.
func IsInsideRex() bool {
	return os.Getenv("REX_BLOCK") != ""
}

// RexSession is the part of `rex new --json` sidestep uses.
type RexSession struct {
	ID string `json:"session_id"`
}

// runRex runs the rex CLI and returns its stdout. It gives up after rexCommandTimeout, so a stuck
// server never blocks sidestep.
func runRex(args ...string) ([]byte, bool) {
	path, err := exec.LookPath("rex")
	if err != nil {
		return nil, false
	}
	ctx, cancel := context.WithTimeout(context.Background(), rexCommandTimeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, path, args...).Output()
	return out, err == nil
}

// OpenRexSession creates a Rex session labelled label with one terminal started in dir. It reports
// false when the rex CLI is missing, fails or answers with no session id.
func OpenRexSession(label, dir string) (RexSession, bool) {
	// The label is a positional argument: a "--" before it would start the COMMAND part instead.
	// Instance names never start with a dash, so it cannot be read as a flag.
	out, ok := runRex("new", label, "--cwd", dir, "--json")
	if !ok {
		return RexSession{}, false
	}
	var session RexSession
	if err := json.Unmarshal(out, &session); err != nil || session.ID == "" {
		return RexSession{}, false
	}
	return session, true
}

type rexClients struct {
	Clients []struct {
		ID string `json:"client_id"`
	} `json:"clients"`
}

// FocusRexSession switches every Rex app showing the current pane's session to sessionID, because
// `rex new` creates a session without displaying it. It reports false when no app switched, for
// example when the app's Remote Control setting is off and it refuses client actions.
func FocusRexSession(sessionID string) bool {
	out, ok := runRex("client", "ls", "-s", os.Getenv("REX_BLOCK"), "--json")
	if !ok {
		return false
	}
	var clients rexClients
	if err := json.Unmarshal(out, &clients); err != nil {
		return false
	}
	switched := false
	for _, client := range clients.Clients {
		if _, ok := runRex("-C", client.ID, "do", "session.select", "session_id="+sessionID); ok {
			switched = true
		}
	}
	return switched
}
