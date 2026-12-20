package trash

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

// macOS ships /usr/bin/trash, which goes through the system file API (FileManager.trashItem):
// no Finder automation prompt, no sound, and many paths in one process.
const binary = "/usr/bin/trash"

func move(paths []string) error {
	var stderr bytes.Buffer
	command := exec.Command(binary, paths...)
	command.Stderr = &stderr
	if err := command.Run(); err != nil {
		return fmt.Errorf("trash failed: %s", firstNonEmpty(strings.TrimSpace(stderr.String()), err.Error()))
	}
	return nil
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
