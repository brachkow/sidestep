package sidestep

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// SetupFile replaces setup detection: one shell command per line, # starts a comment.
const SetupFile = ".sidestepsetup"

var miseConfigs = []string{"mise.toml", ".mise.toml"}

// SetupStep is one command run inside a new instance.
type SetupStep struct {
	Title   string
	Command string
	Args    []string
	// Shell runs Command through sh -c; steps from SetupFile set it.
	Shell bool
}

// SetupResult is the outcome of one step. Err is nil when the step succeeded.
type SetupResult struct {
	Step SetupStep
	Err  error
}

func setupStep(command string, args ...string) SetupStep {
	return SetupStep{Title: strings.Join(append([]string{command}, args...), " "), Command: command, Args: args}
}

type marker struct {
	file string
	step SetupStep
}

// One install per ecosystem: within an ecosystem the first marker found wins, across ecosystems
// every match runs, so a repo with a Python backend and a JS frontend installs both.
var ecosystems = [][]marker{
	{
		{"pnpm-lock.yaml", setupStep("pnpm", "install")},
		{"yarn.lock", setupStep("yarn", "install")},
		{"package-lock.json", setupStep("npm", "install")},
		{"bun.lock", setupStep("bun", "install")},
		{"bun.lockb", setupStep("bun", "install")},
		{"deno.lock", setupStep("deno", "install")},
	},
	{
		{"uv.lock", setupStep("uv", "sync")},
		{"poetry.lock", setupStep("poetry", "install")},
		{"pdm.lock", setupStep("pdm", "install")},
		{"Pipfile.lock", setupStep("pipenv", "sync", "--dev")},
	},
	{{"Gemfile.lock", setupStep("bundle", "install")}},
	{{"Cargo.lock", setupStep("cargo", "fetch")}},
	{{"go.mod", setupStep("go", "mod", "download")}},
	{{"composer.lock", setupStep("composer", "install")}},
	{{"mix.lock", setupStep("mix", "deps.get")}},
	{{"pubspec.lock", setupStep("dart", "pub", "get")}},
	{{"Package.resolved", setupStep("swift", "package", "resolve")}},
}

func readCustomSteps(instanceDir string) ([]SetupStep, bool) {
	contents, err := os.ReadFile(filepath.Join(instanceDir, SetupFile))
	if err != nil {
		return nil, false
	}
	steps := []SetupStep{}
	for _, line := range strings.Split(string(contents), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		steps = append(steps, SetupStep{Title: line, Command: line, Shell: true})
	}
	return steps, true
}

// DetectSetupSteps lists the installs an instance needs: mise first, then one per ecosystem.
func DetectSetupSteps(instanceDir string) []SetupStep {
	if custom, ok := readCustomSteps(instanceDir); ok {
		return custom
	}
	steps := []SetupStep{}
	for _, config := range miseConfigs {
		if exists(filepath.Join(instanceDir, config)) {
			steps = append(steps, setupStep("mise", "trust"), setupStep("mise", "install"))
			break
		}
	}
	for _, ecosystem := range ecosystems {
		for _, candidate := range ecosystem {
			if exists(filepath.Join(instanceDir, candidate.file)) {
				steps = append(steps, candidate.step)
				break
			}
		}
	}
	return steps
}

// RunSetupSteps runs every step in cwd, keeps going after a failure, and sends the steps' own
// output to output.
func RunSetupSteps(steps []SetupStep, cwd string, log Logger, output io.Writer) []SetupResult {
	log = orDefault(log)
	if output == nil {
		output = os.Stderr
	}
	results := make([]SetupResult, 0, len(steps))
	for _, step := range steps {
		log("→ " + step.Title)
		command := exec.Command(step.Command, step.Args...)
		if step.Shell {
			command = exec.Command("/bin/sh", "-c", step.Command)
		}
		command.Dir = cwd
		command.Stdout = output
		command.Stderr = output
		err := command.Run()
		results = append(results, SetupResult{Step: step, Err: err})
		if err != nil {
			log("✗ " + step.Title + " failed: " + err.Error())
		}
	}
	return results
}
