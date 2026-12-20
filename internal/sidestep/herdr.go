package sidestep

import (
	"bufio"
	"encoding/json"
	"net"
	"os"
	"time"
)

const herdrResponseTimeout = 500 * time.Millisecond

type herdrRequest struct {
	ID     string         `json:"id"`
	Method string         `json:"method"`
	Params map[string]any `json:"params"`
}

type herdrResponse struct {
	ID     any             `json:"id"`
	Result json.RawMessage `json:"result"`
	Error  json.RawMessage `json:"error"`
}

// IsInsideHerdr reports whether sidestep runs in a herdr pane.
func IsInsideHerdr() bool {
	return os.Getenv("HERDR_ENV") != "" && os.Getenv("HERDR_SOCKET_PATH") != ""
}

// sendHerdrRequest sends one JSON-RPC line and waits for the response with the same id. It gives
// up after herdrResponseTimeout, so an unresponsive herdr never blocks sidestep.
func sendHerdrRequest(socketPath string, request herdrRequest) (json.RawMessage, bool) {
	connection, err := net.DialTimeout("unix", socketPath, herdrResponseTimeout)
	if err != nil {
		return nil, false
	}
	defer connection.Close()
	_ = connection.SetDeadline(time.Now().Add(herdrResponseTimeout))
	line, err := json.Marshal(request)
	if err != nil {
		return nil, false
	}
	if _, err := connection.Write(append(line, '\n')); err != nil {
		return nil, false
	}
	scanner := bufio.NewScanner(connection)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for scanner.Scan() {
		if len(scanner.Bytes()) == 0 {
			continue
		}
		var response herdrResponse
		if err := json.Unmarshal(scanner.Bytes(), &response); err != nil {
			return nil, false
		}
		if response.ID != request.ID {
			continue
		}
		if response.Error != nil || response.Result == nil {
			return nil, false
		}
		return response.Result, true
	}
	return nil, false
}

// HerdrWorkspace is a workspace herdr opened. WorkspaceID is empty when herdr did not report one.
type HerdrWorkspace struct {
	WorkspaceID string
}

// OpenHerdrWorkspace opens a focused herdr workspace with label, cd-ed into cwd.
func OpenHerdrWorkspace(label, cwd string) (HerdrWorkspace, bool) {
	socketPath := os.Getenv("HERDR_SOCKET_PATH")
	if socketPath == "" {
		return HerdrWorkspace{}, false
	}
	result, ok := sendHerdrRequest(socketPath, herdrRequest{
		ID:     "sidestep-workspace-create",
		Method: "workspace.create",
		Params: map[string]any{"label": label, "cwd": cwd, "focus": true},
	})
	if !ok {
		return HerdrWorkspace{}, false
	}
	var parsed struct {
		Workspace struct {
			WorkspaceID any `json:"workspace_id"`
		} `json:"workspace"`
	}
	_ = json.Unmarshal(result, &parsed)
	id, _ := parsed.Workspace.WorkspaceID.(string)
	return HerdrWorkspace{WorkspaceID: id}, true
}

// NotifyHerdr shows a silent herdr toast. An empty body is left out.
func NotifyHerdr(title, body string) bool {
	socketPath := os.Getenv("HERDR_SOCKET_PATH")
	if socketPath == "" {
		return false
	}
	params := map[string]any{"title": title, "sound": "none"}
	if body != "" {
		params["body"] = body
	}
	_, ok := sendHerdrRequest(socketPath, herdrRequest{
		ID:     "sidestep-notification-show",
		Method: "notification.show",
		Params: params,
	})
	return ok
}
