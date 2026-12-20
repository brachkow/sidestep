package sidestep

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/stoewer/go-strcase"
)

// CreateOptions configures CreateInstance. Zero values mean a copy without a branch argument.
type CreateOptions struct {
	Branch         string
	Worktree       bool
	Log            Logger
	OnCopyProgress CopyProgress
	// SetupOutput receives the output of setup steps. Defaults to stderr.
	SetupOutput io.Writer
}

// CreateResult describes a new instance.
type CreateResult struct {
	Name          string
	ShortName     string
	Path          string
	BranchCreated bool
	SetupResults  []SetupResult
}

// FailedSteps returns the setup steps that failed.
func (result CreateResult) FailedSteps() []SetupResult {
	var failed []SetupResult
	for _, setupResult := range result.SetupResults {
		if setupResult.Err != nil {
			failed = append(failed, setupResult)
		}
	}
	return failed
}

var nonWord = regexp.MustCompile(`[^\p{L}\p{N}]+`)

// KebabCase turns "Fix Login", "fixLogin" or "feature/fix_login" into a name that is safe both as
// a branch and as a single directory.
func KebabCase(value string) string {
	return strings.Trim(strcase.KebabCase(nonWord.ReplaceAllString(value, " ")), "-")
}

func copyWithBranch(root, path, branch string, log Logger, onProgress CopyProgress) (bool, error) {
	log("Copying project → " + path)
	started := time.Now()
	fileCount, err := CopyProject(root, path, onProgress)
	if err != nil {
		return false, err
	}
	files := "files"
	if fileCount == 1 {
		files = "file"
	}
	log(fmt.Sprintf("Copied %d %s in %s", fileCount, files, FormatDuration(time.Since(started))))
	if branch == "" {
		return false, nil
	}
	created, err := CreateBranch(path, branch)
	switch {
	case err != nil:
		log(fmt.Sprintf("✗ branch %q failed: %v", branch, err))
	case created:
		log(fmt.Sprintf("Created and checked out branch %q", branch))
	default:
		log(fmt.Sprintf("Skipped branch %q — not a git repository", branch))
	}
	return created, nil
}

func worktreeWithBranch(root, path, branch string, log Logger) (bool, error) {
	log("Adding worktree → " + path)
	if err := AddWorktree(root, path, branch); err != nil {
		return false, err
	}
	log(fmt.Sprintf("Created and checked out branch %q", branch))
	return true, nil
}

// Without a branch argument a copy gets a branch named after it, unless the source has
// uncommitted work: the copy then stays on the current branch so that work comes along.
func resolveCopyBranch(root, branch, fallback string, log Logger) string {
	if branch != "" {
		return branch
	}
	if !IsGitRepo(root) {
		return ""
	}
	if HasUncommittedChanges(root) {
		log("Uncommitted changes — keeping the current branch")
		return ""
	}
	return fallback
}

// CreateInstance copies root (or adds a worktree) into the sidestep home and runs setup steps.
func CreateInstance(root string, options CreateOptions) (CreateResult, error) {
	log := orDefault(options.Log)
	branch := KebabCase(options.Branch)
	if IsInsideInstance(root) {
		return CreateResult{}, errors.New("refusing to create an instance from inside a sidestep instance")
	}
	if options.Worktree && !IsGitRepo(root) {
		return CreateResult{}, errors.New("--worktree requires a git repository")
	}
	instances, err := ListInstances()
	if err != nil {
		return CreateResult{}, err
	}
	existing := map[string]bool{}
	for _, instance := range instances {
		existing[instance.Name] = true
	}
	generated := GenerateName(existing, ProjectName(root), branch)
	path := filepath.Join(Home(), filepath.FromSlash(generated.Name))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return CreateResult{}, err
	}
	var branchCreated bool
	if options.Worktree {
		worktreeBranch := branch
		if worktreeBranch == "" {
			worktreeBranch = generated.ShortName
		}
		branchCreated, err = worktreeWithBranch(root, path, worktreeBranch, log)
	} else {
		copyBranch := resolveCopyBranch(root, branch, generated.ShortName, log)
		branchCreated, err = copyWithBranch(root, path, copyBranch, log, options.OnCopyProgress)
	}
	if err != nil {
		return CreateResult{}, err
	}
	setupResults := RunSetupSteps(DetectSetupSteps(path), path, log, options.SetupOutput)
	return CreateResult{
		Name:          generated.Name,
		ShortName:     generated.ShortName,
		Path:          path,
		BranchCreated: branchCreated,
		SetupResults:  setupResults,
	}, nil
}
