package sidestep

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func project(t *testing.T) string {
	t.Helper()
	root := filepath.Join(tempDir(t), "my-app")
	mkdir(t, root)
	writeFile(t, filepath.Join(root, "index.ts"), "export {}")
	return root
}

func create(t *testing.T, root string, options CreateOptions) CreateResult {
	t.Helper()
	if options.Log == nil {
		options.Log = quiet.Log
	}
	options.SetupOutput = quiet.SetupOutput
	result, err := CreateInstance(root, options)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func TestCreateInstanceCopiesIntoTheProjectDirOfTheHome(t *testing.T) {
	home := useHome(t)
	root := project(t)

	result := create(t, root, CreateOptions{})

	if !regexp.MustCompile(`^my-app/[a-z]+-[a-z]+$`).MatchString(result.Name) {
		t.Errorf("name %q", result.Name)
	}
	if result.Path != filepath.Join(home, "my-app", result.ShortName) {
		t.Errorf("path %q", result.Path)
	}
	assertExists(t, filepath.Join(result.Path, "index.ts"))
}

func TestCreateInstanceLeavesNoTraceInTheProject(t *testing.T) {
	useHome(t)
	root := project(t)

	create(t, root, CreateOptions{})

	entries, _ := os.ReadDir(root)
	if len(entries) != 1 {
		t.Errorf("project has %d entries", len(entries))
	}
}

func TestCreateInstanceMakesDistinctInstances(t *testing.T) {
	useHome(t)
	root := project(t)

	first := create(t, root, CreateOptions{})
	second := create(t, root, CreateOptions{})

	if first.Path == second.Path {
		t.Error("both runs used the same path")
	}
}

func TestCreateInstanceRefusesToRunFromInsideAnInstance(t *testing.T) {
	useHome(t)
	instance := create(t, project(t), CreateOptions{})

	_, err := CreateInstance(instance.Path, quiet)

	if err == nil || !strings.Contains(err.Error(), "inside a sidestep instance") {
		t.Errorf("err %v", err)
	}
}

func TestCreateInstanceRunsNoSetupWhenNothingIsDiscoverable(t *testing.T) {
	useHome(t)

	result := create(t, project(t), CreateOptions{})

	if len(result.SetupResults) != 0 {
		t.Errorf("setup %+v", result.SetupResults)
	}
}

func TestCreateInstanceLogsTheFileCountAndTime(t *testing.T) {
	useHome(t)
	var logged []string

	create(t, project(t), CreateOptions{Log: func(line string) { logged = append(logged, line) }})

	pattern := regexp.MustCompile(`^Copied 1 file in \d+(ms|\.\ds)$`)
	if !slices.ContainsFunc(logged, pattern.MatchString) {
		t.Errorf("logged %v", logged)
	}
}

func TestCreateInstanceReportsCopyProgress(t *testing.T) {
	useHome(t)
	var last [2]int

	create(t, project(t), CreateOptions{OnCopyProgress: func(copied, total int) { last = [2]int{copied, total} }})

	if last != [2]int{1, 1} {
		t.Errorf("last progress %v", last)
	}
}

func TestCreateInstanceChecksOutTheGivenBranch(t *testing.T) {
	useHome(t)
	root := project(t)
	initGitRepo(t, root)

	result := create(t, root, CreateOptions{Branch: "feature"})

	if got := currentBranch(t, result.Path); got != "feature" || !result.BranchCreated {
		t.Errorf("branch %q, created %v", got, result.BranchCreated)
	}
	if got := currentBranch(t, root); got != "main" {
		t.Errorf("project moved to %q", got)
	}
}

func TestCreateInstanceSkipsTheBranchOutsideGit(t *testing.T) {
	useHome(t)

	result := create(t, project(t), CreateOptions{Branch: "feature"})

	if result.BranchCreated {
		t.Error("branch reported as created")
	}
}

func TestCreateInstanceKeepsTheInstanceWhenTheBranchExists(t *testing.T) {
	useHome(t)
	root := project(t)
	initGitRepo(t, root)
	git(t, root, "branch", "taken")
	mkdir(t, filepath.Join(Home(), "my-app", "taken"))

	result := create(t, root, CreateOptions{Branch: "taken"})

	if result.BranchCreated {
		t.Error("branch reported as created")
	}
	assertExists(t, result.Path)
}

func TestCreateInstanceBranchesFromMainWhileAnotherBranchIsCheckedOut(t *testing.T) {
	for _, base := range []string{"main", "master"} {
		useHome(t)
		root := project(t)
		git(t, root, "init", "-b", base)
		commit(t, root, "init")
		git(t, root, "switch", "-c", "other")
		writeFile(t, filepath.Join(root, "other.txt"), "")
		commit(t, root, "feature work")

		result := create(t, root, CreateOptions{Branch: "feature"})

		assertMissing(t, filepath.Join(result.Path, "other.txt"))
	}
}

func TestCreateInstanceBranchesFromHeadWithoutMainOrMaster(t *testing.T) {
	useHome(t)
	root := project(t)
	git(t, root, "init", "-b", "trunk")
	commit(t, root, "init")
	writeFile(t, filepath.Join(root, "more.txt"), "")
	commit(t, root, "more work")

	result := create(t, root, CreateOptions{Branch: "feature"})

	assertExists(t, filepath.Join(result.Path, "more.txt"))
	if got := currentBranch(t, result.Path); got != "feature" {
		t.Errorf("branch %q", got)
	}
}

func TestCreateInstanceNormalizesTheBranchName(t *testing.T) {
	useHome(t)
	root := project(t)
	initGitRepo(t, root)

	result := create(t, root, CreateOptions{Branch: "Fix Login"})

	if got := currentBranch(t, result.Path); got != "fix-login" {
		t.Errorf("branch %q", got)
	}
	if result.Name != "my-app/fix-login" {
		t.Errorf("name %q", result.Name)
	}
}

func TestCreateInstanceAddsRandomWordsWhenTheBranchInstanceExists(t *testing.T) {
	useHome(t)
	root := project(t)
	initGitRepo(t, root)
	first := create(t, root, CreateOptions{Branch: "fix-login"})

	second := create(t, root, CreateOptions{Branch: "fix-login"})

	if !regexp.MustCompile(`^fix-login-[a-z]+-[a-z]+$`).MatchString(second.ShortName) || second.Name == first.Name {
		t.Errorf("second %q", second.Name)
	}
}

func TestCreateInstanceNamesTheDefaultBranchAfterTheShortName(t *testing.T) {
	useHome(t)
	root := project(t)
	initGitRepo(t, root)

	result := create(t, root, CreateOptions{})

	if got := currentBranch(t, result.Path); got != result.ShortName {
		t.Errorf("branch %q, short name %q", got, result.ShortName)
	}
}

func TestCreateInstanceKeepsTheCurrentBranchWithUncommittedWork(t *testing.T) {
	cases := map[string]func(root string){
		"modified": func(root string) { writeFile(t, filepath.Join(root, "README.md"), "changed") },
		"untracked": func(root string) {
			writeFile(t, filepath.Join(root, "new.txt"), "")
		},
	}
	for label, dirty := range cases {
		useHome(t)
		root := project(t)
		initGitRepo(t, root)
		dirty(root)

		result := create(t, root, CreateOptions{})

		if got := currentBranch(t, result.Path); got != "main" {
			t.Errorf("%s: branch %q", label, got)
		}
	}
}

func TestCreateInstanceCreatesANamedBranchDespiteUncommittedWork(t *testing.T) {
	useHome(t)
	root := project(t)
	initGitRepo(t, root)
	writeFile(t, filepath.Join(root, "new.txt"), "")

	result := create(t, root, CreateOptions{Branch: "feature"})

	if got := currentBranch(t, result.Path); got != "feature" {
		t.Errorf("branch %q", got)
	}
}

func TestCreateInstanceAddsAWorktree(t *testing.T) {
	useHome(t)
	root := project(t)
	initGitRepo(t, root)

	result := create(t, root, CreateOptions{Worktree: true})

	if !strings.Contains(git(t, root, "worktree", "list"), result.Path) {
		t.Error("worktree not listed")
	}
	if got := currentBranch(t, result.Path); got != result.ShortName {
		t.Errorf("branch %q", got)
	}
}

func TestCreateInstanceAddsTheWorktreeOnTheNormalizedBranchFromMain(t *testing.T) {
	useHome(t)
	root := project(t)
	initGitRepo(t, root)
	git(t, root, "switch", "-c", "other")
	writeFile(t, filepath.Join(root, "other.txt"), "")
	commit(t, root, "feature work")

	result := create(t, root, CreateOptions{Worktree: true, Branch: "My Feature"})

	if got := currentBranch(t, result.Path); got != "my-feature" {
		t.Errorf("branch %q", got)
	}
	assertMissing(t, filepath.Join(result.Path, "other.txt"))
}

func TestCreateInstanceRefusesAWorktreeOutsideGit(t *testing.T) {
	useHome(t)

	_, err := CreateInstance(project(t), CreateOptions{Worktree: true, Log: silent})

	if err == nil || !strings.Contains(err.Error(), "--worktree requires a git repository") {
		t.Errorf("err %v", err)
	}
}

func TestKebabCase(t *testing.T) {
	cases := map[string]string{
		"Fix Login":         "fix-login",
		"My-Feature":        "my-feature",
		"fixLoginBug":       "fix-login-bug",
		"feature/fix_login": "feature-fix-login",
		"--x--":             "x",
		"":                  "",
	}
	for input, expected := range cases {
		if got := KebabCase(input); got != expected {
			t.Errorf("KebabCase(%q) = %q, want %q", input, got, expected)
		}
	}
}
