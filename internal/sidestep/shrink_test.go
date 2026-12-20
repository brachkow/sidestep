package sidestep

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func targetPaths(targets []ShrinkTarget) []string {
	paths := []string{}
	for _, target := range targets {
		paths = append(paths, target.Path)
	}
	slices.Sort(paths)
	return paths
}

func TestFindShrinkTargetsFindsDependencyDirs(t *testing.T) {
	home := useHome(t)
	instance := makeInstance(t, home, "app/calm-fox")
	writeFile(t, filepath.Join(instance.Path, "node_modules", "dep", "index.js"), "")
	writeFile(t, filepath.Join(instance.Path, ".wrangler", "state"), "")
	writeFile(t, filepath.Join(instance.Path, "packages", "web", "node_modules", "dep", "index.js"), "")

	got := targetPaths(FindShrinkTargets([]Instance{instance}))

	want := []string{
		filepath.Join(instance.Path, ".wrangler"),
		filepath.Join(instance.Path, "node_modules"),
		filepath.Join(instance.Path, "packages", "web", "node_modules"),
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %v", got)
	}
}

func TestFindShrinkTargetsDoesNotDescendIntoAMatch(t *testing.T) {
	home := useHome(t)
	instance := makeInstance(t, home, "app/calm-fox")
	writeFile(t, filepath.Join(instance.Path, "node_modules", "dep", "node_modules", "inner", "x.js"), "")

	got := targetPaths(FindShrinkTargets([]Instance{instance}))

	if !slices.Equal(got, []string{filepath.Join(instance.Path, "node_modules")}) {
		t.Errorf("got %v", got)
	}
}

func TestFindShrinkTargetsSkipsGitAndFiles(t *testing.T) {
	home := useHome(t)
	instance := makeInstance(t, home, "app/calm-fox")
	writeFile(t, filepath.Join(instance.Path, ".git", "node_modules", "x"), "")
	writeFile(t, filepath.Join(instance.Path, "src", "node_modules"), "a file")

	if got := FindShrinkTargets([]Instance{instance}); len(got) != 0 {
		t.Errorf("got %v", targetPaths(got))
	}
}

func TestFindShrinkTargetsCoversEveryInstanceAndMeasuresSize(t *testing.T) {
	home := useHome(t)
	first := makeInstance(t, home, "app/calm-fox")
	second := makeInstance(t, home, "api/brave-owl")
	writeFile(t, filepath.Join(first.Path, "node_modules", "big"), strings.Repeat("x", 64*1024))
	writeFile(t, filepath.Join(second.Path, ".venv", "lib"), "")

	targets := FindShrinkTargets([]Instance{first, second})

	if len(targets) != 2 {
		t.Fatalf("got %v", targetPaths(targets))
	}
	for _, target := range targets {
		if target.Instance.Name == "app/calm-fox" && target.Bytes < 64*1024 {
			t.Errorf("node_modules measured at %d bytes", target.Bytes)
		}
	}
}

func TestShrinkInstancesTrashesEveryTargetInOneCall(t *testing.T) {
	home := useHome(t)
	calls := fakeTrash(t)
	instance := makeInstance(t, home, "app/calm-fox")
	writeFile(t, filepath.Join(instance.Path, "node_modules", "big"), strings.Repeat("x", 8*1024))
	writeFile(t, filepath.Join(instance.Path, "target", "debug"), "")
	writeFile(t, filepath.Join(instance.Path, "src", "main.rs"), "")
	var logged []string

	result, err := ShrinkInstances([]Instance{instance}, func(line string) { logged = append(logged, line) })

	if err != nil {
		t.Fatal(err)
	}
	if len(*calls) != 1 || len((*calls)[0]) != 2 {
		t.Errorf("calls %v", *calls)
	}
	if result.Bytes < 8*1024 {
		t.Errorf("freed %d bytes", result.Bytes)
	}
	assertExists(t, filepath.Join(instance.Path, "src", "main.rs"))
	if len(logged) != 2 || !strings.HasPrefix(logged[0], "Moving app/calm-fox/") {
		t.Errorf("logged %v", logged)
	}
}

func TestShrinkInstancesTouchesNothingWhenThereIsNothingToShrink(t *testing.T) {
	home := useHome(t)
	calls := fakeTrash(t)
	instance := makeInstance(t, home, "app/calm-fox")

	result, _ := ShrinkInstances([]Instance{instance}, silent)

	if len(*calls) != 0 || len(result.Targets) != 0 {
		t.Errorf("calls %v", *calls)
	}
}
