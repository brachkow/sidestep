package sidestep

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func gitInstance(t *testing.T, home, name string) Instance {
	t.Helper()
	instance := makeInstance(t, home, name)
	initGitRepo(t, instance.Path)
	return instance
}

func TestRemoveInstanceTrashesANonGitInstance(t *testing.T) {
	home := useHome(t)
	calls := fakeTrash(t)
	instance := makeInstance(t, home, "app/calm-fox")

	outcome, err := RemoveInstance(instance, false)

	if err != nil || outcome != Removed {
		t.Fatalf("outcome %q, err %v", outcome, err)
	}
	if !slices.Equal(trashed(calls), []string{instance.Path}) {
		t.Errorf("trashed %v", trashed(calls))
	}
}

func TestRemoveInstanceTrashesACleanGitInstance(t *testing.T) {
	home := useHome(t)
	calls := fakeTrash(t)
	instance := gitInstance(t, home, "app/calm-fox")

	outcome, _ := RemoveInstance(instance, false)

	if outcome != Removed || !slices.Equal(trashed(calls), []string{instance.Path}) {
		t.Errorf("outcome %q, trashed %v", outcome, trashed(calls))
	}
}

func TestRemoveInstanceRefusesUncommittedWork(t *testing.T) {
	cases := map[string]string{"modified": "README.md", "untracked": "new.txt"}
	for label, file := range cases {
		home := useHome(t)
		calls := fakeTrash(t)
		instance := gitInstance(t, home, "app/calm-fox")
		writeFile(t, filepath.Join(instance.Path, file), "changed")

		outcome, _ := RemoveInstance(instance, false)

		if outcome != Dirty || len(*calls) != 0 {
			t.Errorf("%s: outcome %q, trashed %v", label, outcome, trashed(calls))
		}
	}
}

func TestRemoveInstanceRemovesADirtyInstanceWhenForced(t *testing.T) {
	home := useHome(t)
	calls := fakeTrash(t)
	instance := gitInstance(t, home, "app/calm-fox")
	writeFile(t, filepath.Join(instance.Path, "new.txt"), "")

	outcome, _ := RemoveInstance(instance, true)

	if outcome != Removed || len(*calls) != 1 {
		t.Errorf("outcome %q, trashed %v", outcome, trashed(calls))
	}
}

func TestPreviewRemovalTouchesNothing(t *testing.T) {
	home := useHome(t)
	calls := fakeTrash(t)
	clean := gitInstance(t, home, "app/clean")
	dirty := gitInstance(t, home, "app/dirty")
	writeFile(t, filepath.Join(dirty.Path, "new.txt"), "")

	results := []RemoveOutcome{PreviewRemoval(clean, false), PreviewRemoval(dirty, false), PreviewRemoval(dirty, true)}

	if !slices.Equal(results, []RemoveOutcome{Removed, Dirty, Removed}) || len(*calls) != 0 {
		t.Errorf("results %v, trashed %v", results, trashed(calls))
	}
}

func TestRemoveInstanceTrashesACleanWorktreeAndPrunesIt(t *testing.T) {
	home := useHome(t)
	fakeTrash(t)
	repo := filepath.Join(tempDir(t), "repo")
	mkdir(t, repo)
	initGitRepo(t, repo)
	path := filepath.Join(home, "repo", "feature")
	git(t, repo, "worktree", "add", "-b", "feature", path)
	instance, _, _ := FindInstance("repo/feature")

	outcome, _ := RemoveInstance(instance, false)

	if outcome != Removed {
		t.Errorf("outcome %q", outcome)
	}
	if strings.Contains(git(t, repo, "worktree", "list"), path) {
		t.Error("worktree still registered")
	}
}

func TestRemoveInstanceRefusesADirtyWorktree(t *testing.T) {
	home := useHome(t)
	calls := fakeTrash(t)
	repo := filepath.Join(tempDir(t), "repo")
	mkdir(t, repo)
	initGitRepo(t, repo)
	path := filepath.Join(home, "repo", "feature")
	git(t, repo, "worktree", "add", "-b", "feature", path)
	writeFile(t, filepath.Join(path, "new.txt"), "")
	instance, _, _ := FindInstance("repo/feature")

	outcome, _ := RemoveInstance(instance, false)

	if outcome != Dirty || len(*calls) != 0 {
		t.Errorf("outcome %q", outcome)
	}
}

func TestRemoveInstanceRemovesTheProjectDirWithItsLastInstance(t *testing.T) {
	home := useHome(t)
	fakeTrash(t)
	instance := makeInstance(t, home, "app/calm-fox")

	_, _ = RemoveInstance(instance, false)

	assertMissing(t, filepath.Join(home, "app"))
}

func TestRemoveInstanceKeepsTheProjectDirWhileInstancesRemain(t *testing.T) {
	home := useHome(t)
	fakeTrash(t)
	instance := makeInstance(t, home, "app/calm-fox")
	makeInstance(t, home, "app/brave-owl")

	_, _ = RemoveInstance(instance, false)

	assertExists(t, filepath.Join(home, "app", "brave-owl"))
}

func TestRemoveInstanceKeepsTheHomeWhenRemovingAFlatInstance(t *testing.T) {
	home := useHome(t)
	fakeTrash(t)
	mkdir(t, filepath.Join(home, "app-calm-fox", ".git"))
	instance, _, _ := FindInstance("app-calm-fox")

	_, _ = RemoveInstance(instance, true)

	assertExists(t, home)
}
