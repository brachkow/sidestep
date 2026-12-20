package sidestep

import (
	"os"
	"os/exec"
)

// OpenShell runs $SHELL in dir with the terminal attached and returns when the user exits it.
func OpenShell(dir string) {
	shell := os.Getenv("SHELL")
	if shell == "" {
		shell = "/bin/sh"
	}
	command := exec.Command(shell)
	command.Dir = dir
	command.Stdin = os.Stdin
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	_ = command.Run()
}
