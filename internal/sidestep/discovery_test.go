package sidestep

import (
	"bytes"
	"io"
	"path/filepath"
	"slices"
	"testing"
)

func titles(steps []SetupStep) []string {
	result := []string{}
	for _, step := range steps {
		result = append(result, step.Title)
	}
	return result
}

func TestDetectSetupStepsReturnsNothingForAnEmptyProject(t *testing.T) {
	if steps := DetectSetupSteps(tempDir(t)); len(steps) != 0 {
		t.Errorf("got %v", titles(steps))
	}
}

func TestDetectSetupStepsTrustsAndInstallsMise(t *testing.T) {
	for _, config := range []string{"mise.toml", ".mise.toml"} {
		dir := tempDir(t)
		writeFile(t, filepath.Join(dir, config), "")

		if got := titles(DetectSetupSteps(dir)); !slices.Equal(got, []string{"mise trust", "mise install"}) {
			t.Errorf("%s: got %v", config, got)
		}
	}
}

func TestDetectSetupStepsKeepsOneInstallPerEcosystem(t *testing.T) {
	dir := tempDir(t)
	writeFile(t, filepath.Join(dir, "pnpm-lock.yaml"), "")
	writeFile(t, filepath.Join(dir, "package-lock.json"), "")

	if got := titles(DetectSetupSteps(dir)); !slices.Equal(got, []string{"pnpm install"}) {
		t.Errorf("got %v", got)
	}
}

func TestDetectSetupStepsInstallsEveryEcosystemOfAPolyglotProject(t *testing.T) {
	dir := tempDir(t)
	for _, file := range []string{"yarn.lock", "uv.lock", "Gemfile.lock", "go.mod"} {
		writeFile(t, filepath.Join(dir, file), "")
	}

	got := titles(DetectSetupSteps(dir))

	if !slices.Equal(got, []string{"yarn install", "uv sync", "bundle install", "go mod download"}) {
		t.Errorf("got %v", got)
	}
}

func TestDetectSetupStepsOrdersMiseFirst(t *testing.T) {
	dir := tempDir(t)
	writeFile(t, filepath.Join(dir, "pnpm-lock.yaml"), "")
	writeFile(t, filepath.Join(dir, "mise.toml"), "")

	if got := titles(DetectSetupSteps(dir)); !slices.Equal(got, []string{"mise trust", "mise install", "pnpm install"}) {
		t.Errorf("got %v", got)
	}
}

func TestDetectSetupStepsUsesTheSetupFileInsteadOfDetection(t *testing.T) {
	dir := tempDir(t)
	writeFile(t, filepath.Join(dir, "pnpm-lock.yaml"), "")
	writeFile(t, filepath.Join(dir, SetupFile), "# prepare\npnpm install --frozen-lockfile\n\n  pnpm db:migrate  \n")

	steps := DetectSetupSteps(dir)

	if got := titles(steps); !slices.Equal(got, []string{"pnpm install --frozen-lockfile", "pnpm db:migrate"}) {
		t.Errorf("got %v", got)
	}
	if !steps[0].Shell {
		t.Error("a setup file step does not run through the shell")
	}
}

func TestRunSetupStepsRunsInsideTheInstance(t *testing.T) {
	dir := tempDir(t)

	results := RunSetupSteps([]SetupStep{{Title: "touch", Command: "touch", Args: []string{"marker"}}}, dir, silent, io.Discard)

	if results[0].Err != nil {
		t.Fatal(results[0].Err)
	}
	assertExists(t, filepath.Join(dir, "marker"))
}

func TestRunSetupStepsRunsAShellStepThroughTheShell(t *testing.T) {
	dir := tempDir(t)
	var output bytes.Buffer

	RunSetupSteps([]SetupStep{{Title: "echo", Command: "echo one && echo two > second", Shell: true}}, dir, silent, &output)

	if output.String() != "one\n" {
		t.Errorf("output %q", output.String())
	}
	assertExists(t, filepath.Join(dir, "second"))
}

func TestRunSetupStepsReportsAFailureAndContinues(t *testing.T) {
	dir := tempDir(t)
	var logged []string
	steps := []SetupStep{
		{Title: "always fails", Command: "false"},
		{Title: "touch", Command: "touch", Args: []string{"after"}},
	}

	results := RunSetupSteps(steps, dir, func(line string) { logged = append(logged, line) }, io.Discard)

	if results[0].Err == nil || results[1].Err != nil {
		t.Errorf("results %+v", results)
	}
	assertExists(t, filepath.Join(dir, "after"))
	if !slices.ContainsFunc(logged, func(line string) bool { return line == "✗ always fails failed: exit status 1" }) {
		t.Errorf("logged %v", logged)
	}
}
