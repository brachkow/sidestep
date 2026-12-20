package cli

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/brachkow/sidestep/internal/trash"
	"github.com/brachkow/sidestep/internal/ui"
	"github.com/spf13/cobra"
)

type output struct {
	stdout string
	stderr string
	err    error
}

func run(t *testing.T, args ...string) output {
	t.Helper()
	var stdout, stderr bytes.Buffer
	root := NewRootCommand("test")
	root.SetArgs(args)
	root.SetOut(&stdout)
	root.SetErr(&stderr)
	root.SetIn(strings.NewReader(""))
	err := root.Execute()
	return output{stdout: stdout.String(), stderr: stderr.String(), err: err}
}

func useHome(t *testing.T) string {
	t.Helper()
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("SIDESTEP_HOME", home)
	return home
}

func fakeTrash(t *testing.T) *[]string {
	t.Helper()
	trashed := &[]string{}
	t.Cleanup(trash.Replace(func(paths []string) error {
		*trashed = append(*trashed, paths...)
		for _, path := range paths {
			if err := os.RemoveAll(path); err != nil {
				return err
			}
		}
		return nil
	}))
	return trashed
}

func makeInstance(t *testing.T, home, name string, dirty bool) string {
	t.Helper()
	path := filepath.Join(home, filepath.FromSlash(name))
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatal(err)
	}
	if !dirty {
		return path
	}
	command := exec.Command("git", "init", "-b", "main")
	command.Dir = path
	if err := command.Run(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(path, "wip.txt"), []byte("wip"), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// answerChecklist pretends to have a terminal and answers the checklist with pick.
func answerChecklist(t *testing.T, pick func([]ui.CleanCandidate, bool) ([]ui.CleanCandidate, bool, error)) *[][]ui.CleanCandidate {
	t.Helper()
	offered := &[][]ui.CleanCandidate{}
	previousSelect, previousInteractive := selectInstancesToClean, cleanIsInteractive
	selectInstancesToClean = func(candidates []ui.CleanCandidate, preselectDirty bool) ([]ui.CleanCandidate, bool, error) {
		*offered = append(*offered, candidates)
		return pick(candidates, preselectDirty)
	}
	cleanIsInteractive = func(*cobra.Command) bool { return true }
	t.Cleanup(func() { selectInstancesToClean, cleanIsInteractive = previousSelect, previousInteractive })
	return offered
}

func TestCleanListsWhatItWouldRemoveWithoutATerminal(t *testing.T) {
	home := useHome(t)
	trashed := fakeTrash(t)
	makeInstance(t, home, "app/clean", false)
	makeInstance(t, home, "app/dirty", true)

	result := run(t, "clean")

	if len(*trashed) != 0 {
		t.Errorf("trashed %v", *trashed)
	}
	for _, line := range []string{
		`Would move "app/clean" to Trash.`,
		`Would skip "app/dirty" — uncommitted changes (use --force).`,
		"Aborted — nothing was removed.",
	} {
		if !strings.Contains(result.stderr, line) {
			t.Errorf("stderr lacks %q:\n%s", line, result.stderr)
		}
	}
}

func TestCleanWithYesRemovesEveryCleanInstance(t *testing.T) {
	home := useHome(t)
	trashed := fakeTrash(t)
	first := makeInstance(t, home, "app/first", false)
	second := makeInstance(t, home, "api/second", false)
	dirty := makeInstance(t, home, "app/dirty", true)

	run(t, "clean", "--yes")

	slices.Sort(*trashed)
	if !slices.Equal(*trashed, []string{second, first}) {
		t.Errorf("trashed %v", *trashed)
	}
	if _, err := os.Stat(dirty); err != nil {
		t.Error("the dirty instance is gone")
	}
}

func TestCleanWithYesAndForceRemovesDirtyInstances(t *testing.T) {
	home := useHome(t)
	trashed := fakeTrash(t)
	dirty := makeInstance(t, home, "app/dirty", true)

	run(t, "clean", "--yes", "--force")

	if !slices.Equal(*trashed, []string{dirty}) {
		t.Errorf("trashed %v", *trashed)
	}
}

func TestCleanStopsWhenEveryInstanceIsDirty(t *testing.T) {
	home := useHome(t)
	trashed := fakeTrash(t)
	makeInstance(t, home, "app/dirty", true)

	result := run(t, "clean", "--yes")

	if len(*trashed) != 0 || !strings.Contains(result.stderr, "Nothing to remove.") {
		t.Errorf("trashed %v, stderr %s", *trashed, result.stderr)
	}
}

func TestCleanSaysSoWithoutInstances(t *testing.T) {
	useHome(t)

	result := run(t, "clean")

	if !strings.Contains(result.stderr, "No instances to remove.") {
		t.Errorf("stderr %s", result.stderr)
	}
}

func TestCleanOffersEveryInstanceFlaggingDirtyOnes(t *testing.T) {
	home := useHome(t)
	fakeTrash(t)
	makeInstance(t, home, "app/clean", false)
	makeInstance(t, home, "app/dirty", true)
	offered := answerChecklist(t, func([]ui.CleanCandidate, bool) ([]ui.CleanCandidate, bool, error) {
		return nil, true, nil
	})

	run(t, "clean")

	dirty := map[string]bool{}
	for _, candidate := range (*offered)[0] {
		dirty[candidate.Instance.Name] = candidate.Dirty
	}
	if len(dirty) != 2 || dirty["app/clean"] || !dirty["app/dirty"] {
		t.Errorf("offered %v", dirty)
	}
}

func TestCleanRemovesOnlyTheCheckedInstancesAndForcesDirtyOnes(t *testing.T) {
	home := useHome(t)
	trashed := fakeTrash(t)
	makeInstance(t, home, "app/kept", false)
	picked := makeInstance(t, home, "app/picked", true)
	answerChecklist(t, func(candidates []ui.CleanCandidate, _ bool) ([]ui.CleanCandidate, bool, error) {
		var chosen []ui.CleanCandidate
		for _, candidate := range candidates {
			if candidate.Instance.Name == "app/picked" {
				chosen = append(chosen, candidate)
			}
		}
		return chosen, true, nil
	})

	run(t, "clean")

	if !slices.Equal(*trashed, []string{picked}) {
		t.Errorf("trashed %v", *trashed)
	}
}

func TestCleanPassesForceAsPreselection(t *testing.T) {
	home := useHome(t)
	fakeTrash(t)
	makeInstance(t, home, "app/dirty", true)
	var preselected bool
	answerChecklist(t, func(_ []ui.CleanCandidate, preselectDirty bool) ([]ui.CleanCandidate, bool, error) {
		preselected = preselectDirty
		return nil, true, nil
	})

	run(t, "clean", "--force")

	if !preselected {
		t.Error("--force did not preselect dirty instances")
	}
}

func TestCleanRemovesNothingWhenCancelled(t *testing.T) {
	home := useHome(t)
	trashed := fakeTrash(t)
	makeInstance(t, home, "app/clean", false)
	answerChecklist(t, func([]ui.CleanCandidate, bool) ([]ui.CleanCandidate, bool, error) { return nil, false, nil })

	result := run(t, "clean")

	if len(*trashed) != 0 || !strings.Contains(result.stderr, "Aborted — nothing was removed.") {
		t.Errorf("trashed %v, stderr %s", *trashed, result.stderr)
	}
}

func writeBytes(t *testing.T, path string, size int) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, bytes.Repeat([]byte("x"), size), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestShrinkReportsWhatItFreed(t *testing.T) {
	home := useHome(t)
	fakeTrash(t)
	first := makeInstance(t, home, "app/first", false)
	second := makeInstance(t, home, "app/second", false)
	writeBytes(t, filepath.Join(first, "node_modules", "dep"), 100_000)
	writeBytes(t, filepath.Join(second, ".venv", "lib"), 100_000)

	result := run(t, "shrink")

	if !strings.Contains(result.stderr, "from 2 directories across 2 instances.") || !strings.Contains(result.stderr, "Freed ") {
		t.Errorf("stderr %s", result.stderr)
	}
}

func TestShrinkCountsASingleDirectoryInTheSingular(t *testing.T) {
	home := useHome(t)
	fakeTrash(t)
	writeBytes(t, filepath.Join(makeInstance(t, home, "app/first", false), "node_modules", "dep"), 10)

	result := run(t, "shrink")

	if !strings.Contains(result.stderr, "from 1 directory across 1 instance.") {
		t.Errorf("stderr %s", result.stderr)
	}
}

func TestShrinkSaysSoWhenNothingIsLeft(t *testing.T) {
	home := useHome(t)
	fakeTrash(t)

	empty := run(t, "shrink")
	makeInstance(t, home, "app/first", false)
	small := run(t, "shrink")

	if !strings.Contains(empty.stderr, "No instances to shrink.") || !strings.Contains(small.stderr, "Nothing to shrink.") {
		t.Errorf("stderr %q / %q", empty.stderr, small.stderr)
	}
}
