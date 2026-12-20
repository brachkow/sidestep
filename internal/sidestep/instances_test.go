package sidestep

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func instanceNames(t *testing.T) []string {
	t.Helper()
	instances, err := ListInstances()
	if err != nil {
		t.Fatal(err)
	}
	names := []string{}
	for _, instance := range instances {
		names = append(names, instance.Name)
	}
	return names
}

func TestHomeHonoursTheOverride(t *testing.T) {
	home := useHome(t)

	if Home() != home {
		t.Errorf("got %q", Home())
	}
}

func TestHomeDefaultsToDotSidestep(t *testing.T) {
	t.Setenv("HOME", "/home/someone")
	os.Unsetenv("SIDESTEP_HOME")

	if Home() != filepath.Join("/home/someone", Dir) {
		t.Errorf("got %q", Home())
	}
}

func TestListInstancesIsEmptyWithoutAHome(t *testing.T) {
	t.Setenv("SIDESTEP_HOME", filepath.Join(tempDir(t), "missing"))

	if names := instanceNames(t); len(names) != 0 {
		t.Errorf("got %v", names)
	}
}

func TestListInstancesReturnsTheDirectoriesInsideEachProject(t *testing.T) {
	home := useHome(t)
	mkdir(t, filepath.Join(home, "app", "swift-otter"))
	mkdir(t, filepath.Join(home, "app", "fix-login"))
	mkdir(t, filepath.Join(home, "api", "calm-fox"))

	names := instanceNames(t)
	slices.Sort(names)

	if !slices.Equal(names, []string{"api/calm-fox", "app/fix-login", "app/swift-otter"}) {
		t.Errorf("got %v", names)
	}
}

func TestListInstancesSkipsHiddenDirectoriesAndFiles(t *testing.T) {
	home := useHome(t)
	mkdir(t, filepath.Join(home, ".herdr-plugin"))
	mkdir(t, filepath.Join(home, "app", ".cache"))
	writeFile(t, filepath.Join(home, LinksFile), "{}")
	mkdir(t, filepath.Join(home, "app", "swift-otter"))

	if names := instanceNames(t); !slices.Equal(names, []string{"app/swift-otter"}) {
		t.Errorf("got %v", names)
	}
}

func TestListInstancesListsAFlatInstanceAsAWhole(t *testing.T) {
	home := useHome(t)
	mkdir(t, filepath.Join(home, "app-swift-otter", ".git"))
	mkdir(t, filepath.Join(home, "app-swift-otter", "src"))

	if names := instanceNames(t); !slices.Equal(names, []string{"app-swift-otter"}) {
		t.Errorf("got %v", names)
	}
}

func TestListInstancesReportsAbsolutePathsAndCreationDates(t *testing.T) {
	home := useHome(t)
	before := time.Now().Add(-time.Second)
	mkdir(t, filepath.Join(home, "app", "swift-otter"))

	instances, err := ListInstances()

	if err != nil {
		t.Fatal(err)
	}
	if instances[0].Path != filepath.Join(home, "app", "swift-otter") {
		t.Errorf("path %q", instances[0].Path)
	}
	if instances[0].CreatedAt.Before(before) || instances[0].CreatedAt.After(time.Now().Add(time.Second)) {
		t.Errorf("created at %v", instances[0].CreatedAt)
	}
}

func TestListInstancesSortsByCreationDate(t *testing.T) {
	home := useHome(t)
	for _, name := range []string{"zeta", "alpha", "mid"} {
		mkdir(t, filepath.Join(home, "app", name))
		time.Sleep(20 * time.Millisecond)
	}

	if names := instanceNames(t); !slices.Equal(names, []string{"app/zeta", "app/alpha", "app/mid"}) {
		t.Errorf("got %v", names)
	}
}

func TestIsInsideInstance(t *testing.T) {
	home := useHome(t)
	cases := map[string]bool{
		home:                                 true,
		filepath.Join(home, "app", "x", "y"): true,
		filepath.Join("/work", Dir, "x"):     true,
		"/work/projects/app":                 false,
		home + "-other":                      false,
	}
	for dir, expected := range cases {
		if got := IsInsideInstance(dir); got != expected {
			t.Errorf("IsInsideInstance(%q) = %v, want %v", dir, got, expected)
		}
	}
}
