package sidestep

import (
	"os"
	"path/filepath"

	"github.com/brachkow/sidestep/internal/trash"
)

// RemoveOutcome says what RemoveInstance did, or would do.
type RemoveOutcome string

const (
	Removed RemoveOutcome = "removed"
	// Dirty means the instance has uncommitted changes and was kept.
	Dirty RemoveOutcome = "dirty"
)

// os.Remove only deletes an empty directory, so a project dir that still holds instances stays.
func removeEmptyProjectDir(instancePath string) {
	projectDir := filepath.Dir(instancePath)
	if filepath.Dir(projectDir) != Home() {
		return
	}
	_ = os.Remove(projectDir)
}

// PreviewRemoval says what RemoveInstance would do, without touching anything.
func PreviewRemoval(instance Instance, force bool) RemoveOutcome {
	if !force && HasUncommittedChanges(instance.Path) {
		return Dirty
	}
	return Removed
}

// RemoveInstance moves an instance to the Trash. Without force, an instance with uncommitted
// changes is kept.
func RemoveInstance(instance Instance, force bool) (RemoveOutcome, error) {
	if PreviewRemoval(instance, force) == Dirty {
		return Dirty, nil
	}
	parentRepo := WorktreeParent(instance.Path)
	if err := trash.Move(instance.Path); err != nil {
		return "", err
	}
	removeEmptyProjectDir(instance.Path)
	if parentRepo != "" {
		PruneWorktrees(parentRepo)
	}
	return Removed, nil
}
