package sidestep

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/brachkow/sidestep/internal/trash"
)

func TestWorktreeParentResolvesTheRepository(t *testing.T) {
	base := tempDir(t)
	repo := filepath.Join(base, "repo")
	mkdir(t, repo)
	initGitRepo(t, repo)
	worktree := filepath.Join(base, "worktree")
	git(t, repo, "worktree", "add", "-b", "feature", worktree)

	if got := WorktreeParent(worktree); got != repo {
		t.Errorf("got %q, want %q", got, repo)
	}
}

func TestWorktreeParentIsEmptyForARegularRepository(t *testing.T) {
	repo := tempDir(t)
	initGitRepo(t, repo)

	if got := WorktreeParent(repo); got != "" {
		t.Errorf("got %q", got)
	}
}

func TestWorktreeParentIsEmptyOutsideGit(t *testing.T) {
	if got := WorktreeParent(tempDir(t)); got != "" {
		t.Errorf("got %q", got)
	}
}

func TestPruneWorktreesDropsADeletedWorktree(t *testing.T) {
	base := tempDir(t)
	repo := filepath.Join(base, "repo")
	mkdir(t, repo)
	initGitRepo(t, repo)
	worktree := filepath.Join(base, "worktree")
	git(t, repo, "worktree", "add", "-b", "feature", worktree)
	fakeTrash(t)
	if err := trash.Move(worktree); err != nil {
		t.Fatal(err)
	}

	PruneWorktrees(repo)

	if list := git(t, repo, "worktree", "list"); strings.Contains(list, worktree) {
		t.Errorf("worktree still listed:\n%s", list)
	}
}
