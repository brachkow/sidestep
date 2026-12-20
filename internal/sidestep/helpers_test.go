package sidestep

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/brachkow/sidestep/internal/trash"
	"github.com/brianvoe/gofakeit/v7"
)

var quiet = CreateOptions{Log: func(string) {}, SetupOutput: io.Discard}

func silent(string) {}

// tempDir resolves symlinks so paths compare equal to what git and the code report on macOS,
// where the temp dir sits behind /var -> /private/var.
func tempDir(t *testing.T) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

func useHome(t *testing.T) string {
	t.Helper()
	home := tempDir(t)
	t.Setenv("SIDESTEP_HOME", home)
	return home
}

func writeFile(t *testing.T, path, contents string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatal(err)
	}
}

func mkdir(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatal(err)
	}
}

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	command := exec.Command("git", append([]string{
		"-c", "user.email=test@example.com", "-c", "user.name=Test", "-c", "commit.gpgsign=false",
	}, args...)...)
	command.Dir = dir
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, output)
	}
	return string(output)
}

func commit(t *testing.T, dir, message string) {
	t.Helper()
	git(t, dir, "add", ".")
	git(t, dir, "commit", "--allow-empty", "-m", message)
}

func initGitRepo(t *testing.T, dir string) {
	t.Helper()
	git(t, dir, "init", "-b", "main")
	writeFile(t, filepath.Join(dir, "README.md"), gofakeit.Sentence(5))
	commit(t, dir, "init")
}

func currentBranch(t *testing.T, dir string) string {
	t.Helper()
	output := git(t, dir, "rev-parse", "--abbrev-ref", "HEAD")
	return output[:len(output)-1]
}

func assertExists(t *testing.T, path string) {
	t.Helper()
	if !exists(path) {
		t.Errorf("expected %s to exist", path)
	}
}

func assertMissing(t *testing.T, path string) {
	t.Helper()
	if exists(path) {
		t.Errorf("expected %s not to exist", path)
	}
}

// fakeTrash records what would go to the Trash and deletes it, as the Trash would take it away.
func fakeTrash(t *testing.T) *[][]string {
	t.Helper()
	calls := &[][]string{}
	restore := trash.Replace(func(paths []string) error {
		*calls = append(*calls, paths)
		for _, path := range paths {
			if err := os.RemoveAll(path); err != nil {
				return err
			}
		}
		return nil
	})
	t.Cleanup(restore)
	return calls
}

func trashed(calls *[][]string) []string {
	var all []string
	for _, call := range *calls {
		all = append(all, call...)
	}
	return all
}

func makeInstance(t *testing.T, home, name string) Instance {
	t.Helper()
	path := filepath.Join(home, filepath.FromSlash(name))
	mkdir(t, path)
	instance, found, err := FindInstance(name)
	if err != nil || !found {
		t.Fatalf("instance %s not listed: %v", name, err)
	}
	return instance
}

func word() string { return gofakeit.LetterN(8) }
