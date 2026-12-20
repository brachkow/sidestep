package trash

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMoveTakesFilesAway(t *testing.T) {
	if os.Getenv("SIDESTEP_TEST_REAL_TRASH") == "" {
		t.Skip("set SIDESTEP_TEST_REAL_TRASH=1 to exercise the system Trash")
	}
	dir := t.TempDir()
	first := filepath.Join(dir, "first")
	second := filepath.Join(dir, "second")
	for _, path := range []string{first, second} {
		if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	err := Move(first, second)

	if err != nil {
		t.Fatalf("Move: %v", err)
	}
	for _, path := range []string{first, second} {
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Errorf("%s still exists", path)
		}
	}
}

func TestMoveWithNoPathsDoesNothing(t *testing.T) {
	if err := Move(); err != nil {
		t.Fatalf("Move: %v", err)
	}
}
