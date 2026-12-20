// Package sidestep holds the core logic. Functions take explicit inputs (a root dir, an Instance,
// a log callback) and never read the working directory, print, or decide exit codes: that is the
// job of the cli package.
package sidestep

import (
	"fmt"
	"os"
)

// Logger receives one progress line at a time.
type Logger func(line string)

func stderrLogger(line string) { fmt.Fprintln(os.Stderr, line) }

func orDefault(log Logger) Logger {
	if log == nil {
		return stderrLogger
	}
	return log
}

func exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}
