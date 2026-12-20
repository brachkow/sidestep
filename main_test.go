package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// These tests run the built binary, so they cover flag parsing, the default command and the
// stdout/stderr split the way a user or a script sees them.

var binary string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "sidestep-bin")
	if err != nil {
		panic(err)
	}
	binary = filepath.Join(dir, "sidestep")
	build := exec.Command("go", "build", "-o", binary, ".")
	build.Stderr = os.Stderr
	if err := build.Run(); err != nil {
		panic(err)
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

type result struct {
	stdout string
	stderr string
	code   int
}

func (r result) lastLine() string {
	lines := strings.Split(strings.TrimSpace(r.stdout), "\n")
	return lines[len(lines)-1]
}

func tempDir(t *testing.T) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

type fixture struct {
	home string
	root string
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	root := filepath.Join(tempDir(t), "Demo App")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "index.ts"), []byte("export {}"), 0o644); err != nil {
		t.Fatal(err)
	}
	return fixture{home: tempDir(t), root: root}
}

func (f fixture) run(t *testing.T, cwd string, env []string, args ...string) result {
	t.Helper()
	command := exec.Command(binary, args...)
	command.Dir = cwd
	command.Env = append(os.Environ(), "SIDESTEP_HOME="+f.home, "HERDR_ENV=", "HERDR_SOCKET_PATH=", "HERDR_WORKSPACE_ID=", "REX_BLOCK=")
	command.Env = append(command.Env, env...)
	var stdout, stderr strings.Builder
	command.Stdout = &stdout
	command.Stderr = &stderr
	err := command.Run()
	code := 0
	if exitError, ok := err.(*exec.ExitError); ok {
		code = exitError.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	return result{stdout: stdout.String(), stderr: stderr.String(), code: code}
}

func gitIn(t *testing.T, dir string, args ...string) string {
	t.Helper()
	command := exec.Command("git", append([]string{"-c", "user.email=t@example.com", "-c", "user.name=T", "-c", "commit.gpgsign=false"}, args...)...)
	command.Dir = dir
	out, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return string(out)
}

func TestCreatePrintsTheInstancePathAsTheLastLine(t *testing.T) {
	f := newFixture(t)

	for _, args := range [][]string{{"create"}, {}} {
		r := f.run(t, f.root, nil, args...)

		pattern := regexp.MustCompile("^" + regexp.QuoteMeta(f.home) + `/demo-app/[a-z]+-[a-z]+$`)
		if r.code != 0 || !pattern.MatchString(r.lastLine()) {
			t.Fatalf("args %v: code %d, stdout %q, stderr %q", args, r.code, r.stdout, r.stderr)
		}
		if _, err := os.Stat(filepath.Join(r.lastLine(), "index.ts")); err != nil {
			t.Error(err)
		}
		if strings.Count(r.stdout, "\n") != 1 {
			t.Errorf("stdout carries more than the path: %q", r.stdout)
		}
	}
}

func TestCreateNamesTheCopyAfterTheNormalizedBranch(t *testing.T) {
	f := newFixture(t)

	r := f.run(t, f.root, nil, "My-Feature")

	if r.code != 0 || r.lastLine() != filepath.Join(f.home, "demo-app", "my-feature") {
		t.Errorf("code %d, path %q, stderr %s", r.code, r.lastLine(), r.stderr)
	}
}

func TestCreateAddsAWorktree(t *testing.T) {
	f := newFixture(t)
	gitIn(t, f.root, "init", "-b", "main")
	gitIn(t, f.root, "add", ".")
	gitIn(t, f.root, "commit", "-m", "init")

	r := f.run(t, f.root, nil, "create", "--worktree")

	if r.code != 0 || !strings.Contains(gitIn(t, f.root, "worktree", "list"), r.lastLine()) {
		t.Errorf("code %d, stderr %s", r.code, r.stderr)
	}
}

func TestCreateRejectsWorktreeOutsideGit(t *testing.T) {
	f := newFixture(t)

	r := f.run(t, f.root, nil, "-w")

	if r.code != 1 || !strings.Contains(r.stderr, "--worktree requires a git repository") {
		t.Errorf("code %d, stderr %s", r.code, r.stderr)
	}
}

func TestCreateRefusesToRunFromInsideAnInstance(t *testing.T) {
	f := newFixture(t)
	instance := f.run(t, f.root, nil).lastLine()

	r := f.run(t, instance, nil)

	if r.code != 1 || !strings.Contains(r.stderr, "inside a sidestep instance") {
		t.Errorf("code %d, stderr %s", r.code, r.stderr)
	}
}

func TestCreateOpensAFocusedHerdrWorkspaceAndLinksIt(t *testing.T) {
	f := newFixture(t)
	socketDir, err := os.MkdirTemp("/tmp", "herdr")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(socketDir) })
	socketPath := filepath.Join(socketDir, "s")
	listener, err := net.Listen("unix", socketPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })
	requests := make(chan map[string]any, 1)
	go func() {
		connection, err := listener.Accept()
		if err != nil {
			return
		}
		defer connection.Close()
		scanner := bufio.NewScanner(connection)
		if scanner.Scan() {
			var request map[string]any
			_ = json.Unmarshal(scanner.Bytes(), &request)
			requests <- request
			response, _ := json.Marshal(map[string]any{"id": request["id"], "result": map[string]any{"workspace": map[string]any{"workspace_id": "w9"}}})
			_, _ = connection.Write(append(response, '\n'))
		}
	}()

	r := f.run(t, f.root, []string{"HERDR_ENV=1", "HERDR_SOCKET_PATH=" + socketPath})

	request := <-requests
	params := request["params"].(map[string]any)
	if r.code != 0 || request["method"] != "workspace.create" || params["cwd"] != r.lastLine() || params["focus"] != true {
		t.Errorf("code %d, request %v, stderr %s", r.code, request, r.stderr)
	}
	links, _ := os.ReadFile(filepath.Join(f.home, ".herdr-workspaces.json"))
	if !strings.Contains(string(links), `"w9": "demo-app/`) {
		t.Errorf("links %s", links)
	}
}

func TestCreateWarnsButSucceedsWhenHerdrIsUnreachable(t *testing.T) {
	f := newFixture(t)

	r := f.run(t, f.root, []string{"HERDR_ENV=1", "HERDR_SOCKET_PATH=" + filepath.Join(tempDir(t), "missing.sock")})

	if r.code != 0 || !strings.Contains(r.stderr, "Could not open herdr workspace.") || !strings.HasPrefix(r.lastLine(), f.home) {
		t.Errorf("code %d, stderr %s", r.code, r.stderr)
	}
}

// fakeRex puts a rex script on PATH that logs each call's arguments as one line. `rex new` answers
// with a session id and exits with newCode, `rex client ls` lists one app, and the app's
// session.select action exits with selectCode.
func fakeRex(t *testing.T, newCode, selectCode int) (pathEnv, logFile string) {
	t.Helper()
	dir := tempDir(t)
	logFile = filepath.Join(dir, "calls")
	script := fmt.Sprintf(`#!/bin/sh
echo "$*" >> %q
case "$1" in
  new) echo '{"session_id":"session:new"}'; exit %d ;;
  client) echo '{"clients":[{"client_id":"client:app"}]}' ;;
  -C) exit %d ;;
esac
`, logFile, newCode, selectCode)
	if err := os.WriteFile(filepath.Join(dir, "rex"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return "PATH=" + dir + string(os.PathListSeparator) + os.Getenv("PATH"), logFile
}

func rexCalls(t *testing.T, logFile string) []string {
	t.Helper()
	recorded, err := os.ReadFile(logFile)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSpace(string(recorded)), "\n")
}

func TestCreateOpensARexSessionInTheInstanceAndSwitchesToIt(t *testing.T) {
	f := newFixture(t)
	pathEnv, logFile := fakeRex(t, 0, 0)

	r := f.run(t, f.root, []string{pathEnv, "REX_BLOCK=block:1"}, "create", "Feature/Login")

	want := []string{
		"new demo-app/feature-login --cwd " + r.lastLine() + " --json",
		"client ls -s block:1 --json",
		"-C client:app do session.select session_id=session:new",
	}
	if got := rexCalls(t, logFile); r.code != 0 || strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("code %d, stderr %s\nrex calls %q\nwant %q", r.code, r.stderr, got, want)
	}
}

func TestCreateSaysWhereTheRexSessionIsWhenTheAppDoesNotSwitch(t *testing.T) {
	f := newFixture(t)
	pathEnv, _ := fakeRex(t, 0, 1)

	r := f.run(t, f.root, []string{pathEnv, "REX_BLOCK=block:1"}, "create", "login")

	if r.code != 0 || !strings.Contains(r.stderr, "Opened Rex session demo-app/login, but Rex did not switch to it.") {
		t.Errorf("code %d, stderr %s", r.code, r.stderr)
	}
}

func TestCreateWarnsButSucceedsWhenRexFails(t *testing.T) {
	f := newFixture(t)
	pathEnv, _ := fakeRex(t, 1, 0)

	r := f.run(t, f.root, []string{pathEnv, "REX_BLOCK=block:1"})

	if r.code != 0 || !strings.Contains(r.stderr, "Could not open Rex session.") || !strings.HasPrefix(r.lastLine(), f.home) {
		t.Errorf("code %d, stderr %s", r.code, r.stderr)
	}
}

func TestCreatePrefersHerdrOverRex(t *testing.T) {
	f := newFixture(t)
	pathEnv, argsFile := fakeRex(t, 0, 0)

	r := f.run(t, f.root, []string{pathEnv, "REX_BLOCK=block:1", "HERDR_ENV=1", "HERDR_SOCKET_PATH=" + filepath.Join(tempDir(t), "missing.sock")})

	_, err := os.Stat(argsFile)
	if r.code != 0 || !os.IsNotExist(err) {
		t.Errorf("rex was called: code %d, stderr %s", r.code, r.stderr)
	}
}

func TestCleanWithoutATerminalKeepsEverything(t *testing.T) {
	f := newFixture(t)
	instance := f.run(t, f.root, nil).lastLine()

	r := f.run(t, f.root, nil, "clean")

	if _, err := os.Stat(instance); err != nil || !strings.Contains(r.stderr, "Aborted — nothing was removed.") {
		t.Errorf("err %v, stderr %s", err, r.stderr)
	}
}

func TestListPrintsAPlainListWithoutATerminal(t *testing.T) {
	f := newFixture(t)
	instance := f.run(t, f.root, nil).lastLine()

	r := f.run(t, f.root, nil, "list")

	fields := strings.Split(strings.TrimSpace(r.stdout), "\t")
	if len(fields) != 3 || fields[0] != "demo-app/"+filepath.Base(instance) || fields[2] != instance {
		t.Errorf("stdout %q", r.stdout)
	}
}

func TestListRejectsInteractiveWithoutATerminal(t *testing.T) {
	f := newFixture(t)

	r := f.run(t, f.root, nil, "list", "-i")

	if r.code != 1 || !strings.Contains(r.stderr, "--interactive requires a TTY") {
		t.Errorf("code %d, stderr %s", r.code, r.stderr)
	}
}

func TestListReportsWhenThereAreNoInstances(t *testing.T) {
	f := newFixture(t)

	r := f.run(t, f.root, nil, "list")

	if r.code != 0 || !strings.Contains(r.stdout, "No instances.") {
		t.Errorf("code %d, stdout %s", r.code, r.stdout)
	}
}

func TestRemoveErrorsOnAnUnknownName(t *testing.T) {
	f := newFixture(t)

	r := f.run(t, f.root, nil, "remove", "demo-app/missing")

	if r.code != 1 || !strings.Contains(r.stderr, `no instance named "demo-app/missing". Available: none`) {
		t.Errorf("code %d, stderr %s", r.code, r.stderr)
	}
}
