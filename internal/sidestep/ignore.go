package sidestep

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/go-git/go-git/v5/plumbing/format/gitignore"
)

// IgnoreFile replaces DefaultIgnore for a project that has one. It uses gitignore syntax.
const IgnoreFile = ".sidestepignore"

// DefaultIgnore lists what a copy skips: dependency dirs, the sidestep dir and build outputs.
var DefaultIgnore = []string{
	"node_modules/",
	Dir + "/",
	"dist/",
	"build/",
	"out/",
	"coverage/",
	"target/",
	".next/",
	".nuxt/",
	".output/",
	".svelte-kit/",
	".astro/",
	".parcel-cache/",
	".turbo/",
	".vite/",
	".cache/",
	".venv/",
	"venv/",
	"__pycache__/",
	".pytest_cache/",
	".mypy_cache/",
	".ruff_cache/",
	".gradle/",
	".tox/",
	".bundle/",
	"vendor/bundle/",
	"Pods/",
	".dart_tool/",
	"_build/",
	".elixir_ls/",
	".stack-work/",
	".terraform/",
	".direnv/",
}

// IgnoreMatcher reports whether a path relative to the project root is skipped.
type IgnoreMatcher func(relativePath string, isDirectory bool) bool

// NewIgnoreMatcher builds a matcher from gitignore lines. Blank lines and comments are skipped.
func NewIgnoreMatcher(lines []string) IgnoreMatcher {
	var patterns []gitignore.Pattern
	for _, line := range lines {
		line = strings.TrimRight(line, " \t\r")
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		patterns = append(patterns, gitignore.ParsePattern(line, nil))
	}
	matcher := gitignore.NewMatcher(patterns)
	return func(relativePath string, isDirectory bool) bool {
		return matcher.Match(strings.Split(filepath.ToSlash(relativePath), "/"), isDirectory)
	}
}

// ReadIgnorePatterns returns the lines of the project's IgnoreFile, else DefaultIgnore.
func ReadIgnorePatterns(root string) []string {
	contents, err := os.ReadFile(filepath.Join(root, IgnoreFile))
	if err != nil {
		return DefaultIgnore
	}
	return strings.Split(string(contents), "\n")
}

// LoadIgnoreMatcher builds the matcher for a project root.
func LoadIgnoreMatcher(root string) IgnoreMatcher {
	return NewIgnoreMatcher(ReadIgnorePatterns(root))
}
