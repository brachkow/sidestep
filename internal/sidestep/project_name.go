package sidestep

import (
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

var nonAlphanumeric = regexp.MustCompile(`[^a-z0-9]+`)

func sanitize(value string) string {
	return strings.Trim(nonAlphanumeric.ReplaceAllString(strings.ToLower(value), "-"), "-")
}

// ProjectName names the project dir in the home: the repo name of the origin remote, else the
// name of the root directory.
func ProjectName(root string) string {
	command := exec.Command("git", "remote", "get-url", "origin")
	command.Dir = root
	if output, err := command.Output(); err == nil {
		remote := path.Base(strings.TrimSpace(string(output)))
		if fromRemote := sanitize(strings.TrimSuffix(remote, ".git")); fromRemote != "" {
			return fromRemote
		}
	}
	return sanitize(filepath.Base(root))
}
