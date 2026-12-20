package sidestep

import (
	"path/filepath"
	"testing"
)

func TestProjectNameUsesTheFolderNameOutsideGit(t *testing.T) {
	root := filepath.Join(tempDir(t), "my-app")
	mkdir(t, root)

	if got := ProjectName(root); got != "my-app" {
		t.Errorf("got %q", got)
	}
}

func TestProjectNameUsesTheFolderNameWithoutOrigin(t *testing.T) {
	root := filepath.Join(tempDir(t), "my-app")
	mkdir(t, root)
	git(t, root, "init", "-b", "main")

	if got := ProjectName(root); got != "my-app" {
		t.Errorf("got %q", got)
	}
}

func TestProjectNameUsesTheRepoNameFromOrigin(t *testing.T) {
	remotes := map[string]string{
		"https://github.com/acme/widgets.git": "widgets",
		"git@github.com:acme/gadgets.git":     "gadgets",
	}
	for remote, expected := range remotes {
		root := filepath.Join(tempDir(t), "checkout")
		mkdir(t, root)
		git(t, root, "init", "-b", "main")
		git(t, root, "remote", "add", "origin", remote)

		if got := ProjectName(root); got != expected {
			t.Errorf("ProjectName with %s = %q, want %q", remote, got, expected)
		}
	}
}

func TestProjectNameSanitizesForDirectoryUse(t *testing.T) {
	root := filepath.Join(tempDir(t), "My App_v2!")
	mkdir(t, root)

	if got := ProjectName(root); got != "my-app-v2" {
		t.Errorf("got %q", got)
	}
}
