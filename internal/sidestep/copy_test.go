package sidestep

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
)

func copyRoot(t *testing.T) (string, string) {
	t.Helper()
	base := tempDir(t)
	root := filepath.Join(base, "project")
	mkdir(t, root)
	return root, filepath.Join(base, "copy")
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(contents)
}

func TestCopyProjectCopiesRegularFiles(t *testing.T) {
	root, destination := copyRoot(t)
	contents := gofakeit.Paragraph(2, 3, 10, " ")
	writeFile(t, filepath.Join(root, "src", "index.ts"), contents)

	if _, err := CopyProject(root, destination, nil); err != nil {
		t.Fatal(err)
	}

	if got := readFile(t, filepath.Join(destination, "src", "index.ts")); got != contents {
		t.Errorf("got %q", got)
	}
}

func TestCopyProjectKeepsTheExecutableBit(t *testing.T) {
	root, destination := copyRoot(t)
	script := filepath.Join(root, "run.sh")
	writeFile(t, script, "#!/bin/sh\n")
	if err := os.Chmod(script, 0o755); err != nil {
		t.Fatal(err)
	}

	if _, err := CopyProject(root, destination, nil); err != nil {
		t.Fatal(err)
	}

	info, err := os.Stat(filepath.Join(destination, "run.sh"))
	if err != nil || info.Mode().Perm()&0o100 == 0 {
		t.Errorf("mode %v, err %v", info.Mode(), err)
	}
}

func TestCopyProjectCopiesDotfilesAndGit(t *testing.T) {
	root, destination := copyRoot(t)
	writeFile(t, filepath.Join(root, ".env"), "A=1")
	writeFile(t, filepath.Join(root, ".git", "HEAD"), "ref: refs/heads/main")

	if _, err := CopyProject(root, destination, nil); err != nil {
		t.Fatal(err)
	}

	assertExists(t, filepath.Join(destination, ".env"))
	assertExists(t, filepath.Join(destination, ".git", "HEAD"))
}

func TestCopyProjectSkipsNodeModulesAtAnyDepth(t *testing.T) {
	root, destination := copyRoot(t)
	writeFile(t, filepath.Join(root, "node_modules", "dep", "index.js"), "")
	writeFile(t, filepath.Join(root, "packages", "web", "node_modules", "dep", "index.js"), "")
	writeFile(t, filepath.Join(root, "packages", "web", "index.js"), "")

	if _, err := CopyProject(root, destination, nil); err != nil {
		t.Fatal(err)
	}

	assertMissing(t, filepath.Join(destination, "node_modules"))
	assertMissing(t, filepath.Join(destination, "packages", "web", "node_modules"))
	assertExists(t, filepath.Join(destination, "packages", "web", "index.js"))
}

func TestCopyProjectSkipsBuildOutputsByDefault(t *testing.T) {
	root, destination := copyRoot(t)
	for _, dir := range []string{"dist", ".next", "target", ".venv", Dir} {
		writeFile(t, filepath.Join(root, dir, "file"), "")
	}

	if _, err := CopyProject(root, destination, nil); err != nil {
		t.Fatal(err)
	}

	for _, dir := range []string{"dist", ".next", "target", ".venv", Dir} {
		assertMissing(t, filepath.Join(destination, dir))
	}
}

func TestCopyProjectUsesTheProjectIgnoreFileInsteadOfTheDefaults(t *testing.T) {
	root, destination := copyRoot(t)
	writeFile(t, filepath.Join(root, IgnoreFile), "secrets/\n")
	writeFile(t, filepath.Join(root, "secrets", "key"), "")
	writeFile(t, filepath.Join(root, "dist", "app.js"), "")

	if _, err := CopyProject(root, destination, nil); err != nil {
		t.Fatal(err)
	}

	assertMissing(t, filepath.Join(destination, "secrets"))
	assertExists(t, filepath.Join(destination, "dist", "app.js"))
}

func TestCopyProjectCopiesEmptyDirectories(t *testing.T) {
	root, destination := copyRoot(t)
	mkdir(t, filepath.Join(root, "empty"))

	if _, err := CopyProject(root, destination, nil); err != nil {
		t.Fatal(err)
	}

	assertExists(t, filepath.Join(destination, "empty"))
}

func TestCopyProjectRecreatesSymlinks(t *testing.T) {
	root, destination := copyRoot(t)
	writeFile(t, filepath.Join(root, "target.txt"), "x")
	if err := os.Symlink("target.txt", filepath.Join(root, "link.txt")); err != nil {
		t.Fatal(err)
	}

	if _, err := CopyProject(root, destination, nil); err != nil {
		t.Fatal(err)
	}

	link, err := os.Readlink(filepath.Join(destination, "link.txt"))
	if err != nil || link != "target.txt" {
		t.Errorf("link %q, err %v", link, err)
	}
}

func TestCopyProjectCountsCopiedFilesOnly(t *testing.T) {
	root, destination := copyRoot(t)
	writeFile(t, filepath.Join(root, "a"), "")
	writeFile(t, filepath.Join(root, "b", "c"), "")
	writeFile(t, filepath.Join(root, "node_modules", "d"), "")

	count, err := CopyProject(root, destination, nil)

	if err != nil || count != 2 {
		t.Errorf("count %d, err %v", count, err)
	}
}

func TestCopyProjectCopiesMoreFilesThanItsConcurrency(t *testing.T) {
	root, destination := copyRoot(t)
	total := copyConcurrency*3 + 1
	for index := range total {
		writeFile(t, filepath.Join(root, fmt.Sprintf("file-%d", index)), fmt.Sprint(index))
	}

	count, err := CopyProject(root, destination, nil)

	if err != nil || count != total {
		t.Fatalf("count %d, err %v", count, err)
	}
	for index := range total {
		assertExists(t, filepath.Join(destination, fmt.Sprintf("file-%d", index)))
	}
}

func TestCopyProjectReportsProgressFromZeroToTheTotal(t *testing.T) {
	root, destination := copyRoot(t)
	for index := range 5 {
		writeFile(t, filepath.Join(root, fmt.Sprint(index)), "")
	}
	var mutex sync.Mutex
	var calls [][2]int

	_, err := CopyProject(root, destination, func(copied, total int) {
		mutex.Lock()
		defer mutex.Unlock()
		calls = append(calls, [2]int{copied, total})
	})

	if err != nil {
		t.Fatal(err)
	}
	if len(calls) != 6 || calls[0] != [2]int{0, 5} || calls[5] != [2]int{5, 5} {
		t.Errorf("calls %v", calls)
	}
}
