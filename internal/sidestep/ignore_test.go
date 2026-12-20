package sidestep

import (
	"path/filepath"
	"slices"
	"testing"
)

func TestReadIgnorePatternsFallsBackToTheDefaults(t *testing.T) {
	root := tempDir(t)

	if got := ReadIgnorePatterns(root); !slices.Equal(got, DefaultIgnore) {
		t.Errorf("got %v", got)
	}
}

func TestReadIgnorePatternsReadsTheProjectFile(t *testing.T) {
	root := tempDir(t)
	writeFile(t, filepath.Join(root, IgnoreFile), "secrets/\n*.log")

	if got := ReadIgnorePatterns(root); !slices.Equal(got, []string{"secrets/", "*.log"}) {
		t.Errorf("got %v", got)
	}
}

func TestLoadIgnoreMatcherReplacesTheDefaults(t *testing.T) {
	root := tempDir(t)
	writeFile(t, filepath.Join(root, IgnoreFile), "secrets/")
	matcher := LoadIgnoreMatcher(root)

	if matcher("dist", true) {
		t.Error("dist is ignored although the project file does not list it")
	}
	if !matcher("secrets", true) {
		t.Error("secrets is not ignored")
	}
}

func TestLoadIgnoreMatcherIgnoresDefaultOutputs(t *testing.T) {
	matcher := LoadIgnoreMatcher(tempDir(t))

	for _, dir := range []string{"node_modules", "dist", ".next", ".venv", Dir} {
		if !matcher(dir, true) {
			t.Errorf("%s is not ignored", dir)
		}
	}
}

func TestIgnoreMatcherMatchesADirectoryPatternAtAnyDepth(t *testing.T) {
	matcher := NewIgnoreMatcher([]string{"node_modules/"})

	if !matcher(filepath.Join("packages", "web", "node_modules"), true) {
		t.Error("nested node_modules is not ignored")
	}
}

func TestIgnoreMatcherLeavesAFileNamedLikeADirectoryPatternAlone(t *testing.T) {
	matcher := NewIgnoreMatcher([]string{"build/"})

	if matcher("build", false) {
		t.Error("a file named build is ignored")
	}
}

func TestIgnoreMatcherMatchesFilePatterns(t *testing.T) {
	matcher := NewIgnoreMatcher([]string{"*.log"})

	if !matcher(filepath.Join("logs", "app.log"), false) {
		t.Error("app.log is not ignored")
	}
	if matcher("app.txt", false) {
		t.Error("app.txt is ignored")
	}
}

func TestIgnoreMatcherAnchorsLeadingSlashPatterns(t *testing.T) {
	matcher := NewIgnoreMatcher([]string{"/out"})

	if !matcher("out", true) {
		t.Error("top-level out is not ignored")
	}
	if matcher(filepath.Join("src", "out"), true) {
		t.Error("nested out is ignored")
	}
}

func TestIgnoreMatcherHonoursNegations(t *testing.T) {
	matcher := NewIgnoreMatcher([]string{"*.env", "!example.env"})

	if !matcher("local.env", false) {
		t.Error("local.env is not ignored")
	}
	if matcher("example.env", false) {
		t.Error("example.env is ignored")
	}
}

func TestIgnoreMatcherSkipsCommentsAndBlankLines(t *testing.T) {
	matcher := NewIgnoreMatcher([]string{"# dist/", "", "   ", "tmp/\r"})

	if matcher("dist", true) {
		t.Error("a commented pattern applies")
	}
	if !matcher("tmp", true) {
		t.Error("a pattern with a carriage return does not apply")
	}
}
