package sidestep

import (
	"bufio"
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

type fakeHerdr struct {
	mutex    sync.Mutex
	received []map[string]any
}

func (server *fakeHerdr) requests() []map[string]any {
	server.mutex.Lock()
	defer server.mutex.Unlock()
	return append([]map[string]any(nil), server.received...)
}

// startHerdr listens on a short socket path (macOS caps unix socket paths at 104 bytes) and
// answers each request with respond, or stays silent when it returns nil.
func startHerdr(t *testing.T, respond func(request map[string]any) map[string]any) *fakeHerdr {
	t.Helper()
	dir, err := os.MkdirTemp("/tmp", "herdr")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	socketPath := filepath.Join(dir, "s")
	listener, err := net.Listen("unix", socketPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })
	t.Setenv("HERDR_ENV", "1")
	t.Setenv("HERDR_SOCKET_PATH", socketPath)
	server := &fakeHerdr{}
	go func() {
		for {
			connection, err := listener.Accept()
			if err != nil {
				return
			}
			go func() {
				defer connection.Close()
				scanner := bufio.NewScanner(connection)
				for scanner.Scan() {
					var request map[string]any
					_ = json.Unmarshal(scanner.Bytes(), &request)
					server.mutex.Lock()
					server.received = append(server.received, request)
					server.mutex.Unlock()
					if response := respond(request); response != nil {
						line, _ := json.Marshal(response)
						_, _ = connection.Write(append(line, '\n'))
					}
				}
			}()
		}
	}()
	return server
}

func TestIsInsideHerdrNeedsBothVariables(t *testing.T) {
	t.Setenv("HERDR_ENV", "1")
	t.Setenv("HERDR_SOCKET_PATH", "/tmp/herdr.sock")
	if !IsInsideHerdr() {
		t.Error("not detected with both variables")
	}
	for _, variable := range []string{"HERDR_ENV", "HERDR_SOCKET_PATH"} {
		t.Run(variable, func(t *testing.T) {
			t.Setenv(variable, "")
			if IsInsideHerdr() {
				t.Errorf("detected without %s", variable)
			}
		})
	}
}

func TestOpenHerdrWorkspaceSendsAFocusedCreateRequest(t *testing.T) {
	server := startHerdr(t, func(request map[string]any) map[string]any {
		return map[string]any{"id": request["id"], "result": map[string]any{}}
	})

	_, ok := OpenHerdrWorkspace("brave-otter", "/instances/app/brave-otter")

	requests := server.requests()
	if !ok || len(requests) != 1 {
		t.Fatalf("ok %v, requests %v", ok, requests)
	}
	params := requests[0]["params"].(map[string]any)
	if requests[0]["method"] != "workspace.create" || params["label"] != "brave-otter" ||
		params["cwd"] != "/instances/app/brave-otter" || params["focus"] != true {
		t.Errorf("request %v", requests[0])
	}
}

func TestOpenHerdrWorkspaceReturnsTheWorkspaceID(t *testing.T) {
	startHerdr(t, func(request map[string]any) map[string]any {
		return map[string]any{"id": request["id"], "result": map[string]any{"workspace": map[string]any{"workspace_id": "w7"}}}
	})

	workspace, ok := OpenHerdrWorkspace("x", "/x")

	if !ok || workspace.WorkspaceID != "w7" {
		t.Errorf("ok %v, workspace %+v", ok, workspace)
	}
}

func TestOpenHerdrWorkspaceSucceedsWithoutAnID(t *testing.T) {
	startHerdr(t, func(request map[string]any) map[string]any {
		return map[string]any{"id": request["id"], "result": nil}
	})

	workspace, ok := OpenHerdrWorkspace("x", "/x")

	if !ok || workspace.WorkspaceID != "" {
		t.Errorf("ok %v, workspace %+v", ok, workspace)
	}
}

func TestOpenHerdrWorkspaceFailsOnAnErrorResponse(t *testing.T) {
	startHerdr(t, func(request map[string]any) map[string]any {
		return map[string]any{"id": request["id"], "error": map[string]any{"message": "nope"}}
	})

	if _, ok := OpenHerdrWorkspace("x", "/x"); ok {
		t.Error("succeeded")
	}
}

func TestOpenHerdrWorkspaceFailsWithoutASocket(t *testing.T) {
	t.Setenv("HERDR_SOCKET_PATH", filepath.Join(tempDir(t), "missing.sock"))

	if _, ok := OpenHerdrWorkspace("x", "/x"); ok {
		t.Error("succeeded")
	}
}

func TestOpenHerdrWorkspaceGivesUpWhenHerdrNeverAnswers(t *testing.T) {
	startHerdr(t, func(map[string]any) map[string]any { return nil })
	started := time.Now()

	_, ok := OpenHerdrWorkspace("x", "/x")

	if ok || time.Since(started) > 2*time.Second {
		t.Errorf("ok %v after %v", ok, time.Since(started))
	}
}

func TestNotifyHerdrSendsASilentNotification(t *testing.T) {
	server := startHerdr(t, func(request map[string]any) map[string]any {
		return map[string]any{"id": request["id"], "result": map[string]any{}}
	})

	ok := NotifyHerdr("Kept", "app/x has uncommitted changes")

	requests := server.requests()
	if !ok || len(requests) != 1 || requests[0]["method"] != "notification.show" {
		t.Fatalf("ok %v, requests %v", ok, requests)
	}
	params := requests[0]["params"].(map[string]any)
	if params["title"] != "Kept" || params["body"] != "app/x has uncommitted changes" || params["sound"] != "none" {
		t.Errorf("params %v", params)
	}
}

func TestNotifyHerdrFailsWithoutASocket(t *testing.T) {
	t.Setenv("HERDR_SOCKET_PATH", filepath.Join(tempDir(t), "missing.sock"))

	if NotifyHerdr("x", "") {
		t.Error("succeeded")
	}
}
