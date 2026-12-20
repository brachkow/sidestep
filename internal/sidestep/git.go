package sidestep

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

func runGit(dir string, args ...string) (string, error) {
	var stdout, stderr bytes.Buffer
	command := exec.Command("git", args...)
	command.Dir = dir
	command.Stdout = &stdout
	command.Stderr = &stderr
	if err := command.Run(); err != nil {
		detail := strings.TrimSpace(stderr.String())
		if detail == "" {
			detail = err.Error()
		}
		return "", fmt.Errorf("git %s: %s", strings.Join(args, " "), detail)
	}
	return stdout.String(), nil
}

// IsGitRepo reports whether dir is the top of a repository or worktree.
func IsGitRepo(dir string) bool { return exists(filepath.Join(dir, ".git")) }

func branchExists(dir, branch string) bool {
	_, err := runGit(dir, "show-ref", "--verify", "--quiet", "refs/heads/"+branch)
	return err == nil
}

// Branches start from main or master when one exists, else from HEAD.
func resolveBaseBranch(dir string) string {
	for _, candidate := range []string{"main", "master"} {
		if branchExists(dir, candidate) {
			return candidate
		}
	}
	return ""
}

// CreateBranch creates and checks out branch in dir. It returns false for a non-git dir.
func CreateBranch(dir, branch string) (bool, error) {
	if !IsGitRepo(dir) {
		return false, nil
	}
	args := []string{"switch", "-c", branch}
	if base := resolveBaseBranch(dir); base != "" {
		args = append(args, base)
	}
	if _, err := runGit(dir, args...); err != nil {
		return false, err
	}
	return true, nil
}

// AddWorktree adds a worktree at path on a new branch.
func AddWorktree(root, path, branch string) error {
	args := []string{"worktree", "add", "-b", branch, path}
	if base := resolveBaseBranch(root); base != "" {
		args = append(args, base)
	}
	_, err := runGit(root, args...)
	return err
}

var gitdirLine = regexp.MustCompile(`(?m)^gitdir: (.*)$`)

// WorktreeParent returns the repository a worktree belongs to, or "" when dir is not a worktree.
// A worktree has a .git file, not a directory, that points into <repo>/.git/worktrees/.
func WorktreeParent(dir string) string {
	gitPath := filepath.Join(dir, ".git")
	info, err := os.Stat(gitPath)
	if err != nil || !info.Mode().IsRegular() {
		return ""
	}
	content, err := os.ReadFile(gitPath)
	if err != nil {
		return ""
	}
	match := gitdirLine.FindStringSubmatch(string(content))
	if match == nil {
		return ""
	}
	gitdir := strings.TrimSpace(match[1])
	sep := string(filepath.Separator)
	index := strings.LastIndex(gitdir, sep+".git"+sep+"worktrees"+sep)
	if index == -1 {
		return ""
	}
	return gitdir[:index]
}

// PruneWorktrees drops the records of worktrees whose directory is gone.
func PruneWorktrees(repoRoot string) {
	_, _ = runGit(repoRoot, "worktree", "prune")
}

// HasUncommittedChanges counts untracked files as changes. A status that fails counts as dirty,
// so a broken repo is never removed without --force.
func HasUncommittedChanges(dir string) bool {
	if !IsGitRepo(dir) {
		return false
	}
	status, err := runGit(dir, "status", "--porcelain")
	if err != nil {
		return true
	}
	return strings.TrimSpace(status) != ""
}
