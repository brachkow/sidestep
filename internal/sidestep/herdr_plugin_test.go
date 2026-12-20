package sidestep

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestPluginDirIsHiddenFromTheInstanceList(t *testing.T) {
	useHome(t)
	mkdir(t, PluginDir())

	if names := instanceNames(t); len(names) != 0 {
		t.Errorf("got %v", names)
	}
}

func TestHookCommandRunsTheLauncherDirectly(t *testing.T) {
	got := HookCommand("/opt/homebrew/bin/sidestep")

	if !slices.Equal(got, []string{"/opt/homebrew/bin/sidestep", "herdr", "prune"}) {
		t.Errorf("got %v", got)
	}
}

func TestLauncherPathKeepsTheSymlinkFromPath(t *testing.T) {
	bin := tempDir(t)
	target := filepath.Join(tempDir(t), "sidestep-1.2.3")
	writeFile(t, target, "")
	if err := os.Chmod(target, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(bin, "sidestep")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)

	got, err := LauncherPath("sidestep")

	if err != nil || got != filepath.Join(bin, "sidestep") {
		t.Errorf("got %q, err %v", got, err)
	}
}

func TestPluginManifestHooksPruneOntoWorkspaceClosed(t *testing.T) {
	manifest := PluginManifest([]string{"/usr/local/bin/sidestep", "herdr", "prune"}, "1.2.3")

	for _, line := range []string{
		`id = "sidestep.prune"`,
		`version = "1.2.3"`,
		`on = "workspace.closed"`,
		`command = ["/usr/local/bin/sidestep","herdr","prune"]`,
	} {
		if !strings.Contains(manifest, line) {
			t.Errorf("manifest lacks %s:\n%s", line, manifest)
		}
	}
}
