package sidestep

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/djherbis/times"
)

// Dir is the name of the sidestep home under the user's home directory.
const Dir = ".sidestep"

// Home is where instances live: SIDESTEP_HOME when set, else ~/.sidestep.
func Home() string {
	if home, ok := os.LookupEnv("SIDESTEP_HOME"); ok {
		return home
	}
	userHome, err := os.UserHomeDir()
	if err != nil {
		return Dir
	}
	return filepath.Join(userHome, Dir)
}

// Instance is one copy or worktree. Name is "<project>/<short-name>" and doubles as its path
// under Home.
type Instance struct {
	Name      string
	Path      string
	CreatedAt time.Time
}

func visibleDirectories(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var names []string
	for _, entry := range entries {
		if entry.IsDir() && !strings.HasPrefix(entry.Name(), ".") {
			names = append(names, entry.Name())
		}
	}
	return names
}

// Instances live in <home>/<project>/<short-name>. Instances made before that layout sit directly
// in the home as <project>-<short-name>; they are told apart from project dirs by their own .git.
func instanceNamesIn(home, entry string) []string {
	if exists(filepath.Join(home, entry, ".git")) {
		return []string{entry}
	}
	var names []string
	for _, child := range visibleDirectories(filepath.Join(home, entry)) {
		names = append(names, entry+"/"+child)
	}
	return names
}

func createdAt(path string) (time.Time, error) {
	stamps, err := times.Stat(path)
	if err != nil {
		return time.Time{}, err
	}
	if stamps.HasBirthTime() {
		return stamps.BirthTime(), nil
	}
	return stamps.ModTime(), nil
}

// ListInstances returns every instance in Home, oldest first.
func ListInstances() ([]Instance, error) {
	home := Home()
	var instances []Instance
	for _, entry := range visibleDirectories(home) {
		for _, name := range instanceNamesIn(home, entry) {
			path := filepath.Join(home, filepath.FromSlash(name))
			created, err := createdAt(path)
			if err != nil {
				return nil, err
			}
			instances = append(instances, Instance{Name: name, Path: path, CreatedAt: created})
		}
	}
	slices.SortStableFunc(instances, func(a, b Instance) int { return a.CreatedAt.Compare(b.CreatedAt) })
	return instances, nil
}

// FindInstance returns the instance with the given name.
func FindInstance(name string) (Instance, bool, error) {
	instances, err := ListInstances()
	if err != nil {
		return Instance{}, false, err
	}
	for _, instance := range instances {
		if instance.Name == name {
			return instance, true, nil
		}
	}
	return Instance{}, false, nil
}

// IsInsideInstance reports whether dir is in the sidestep home or any .sidestep directory.
func IsInsideInstance(dir string) bool {
	home := Home()
	sep := string(filepath.Separator)
	return slices.Contains(strings.Split(dir, sep), Dir) || dir == home || strings.HasPrefix(dir, home+sep)
}
