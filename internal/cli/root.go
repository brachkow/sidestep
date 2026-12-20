// Package cli wires the commands. Only this package reads the working directory, writes to the
// terminal and decides the exit code. Results go to stdout, progress and errors to stderr, so
// $(sidestep create) yields just the path.
package cli

import (
	"context"
	"fmt"
	"io"
	"os"

	"charm.land/fang/v2"
	"github.com/charmbracelet/x/term"
	"github.com/spf13/cobra"
)

func isTerminal(stream any) bool {
	file, ok := stream.(*os.File)
	return ok && term.IsTerminal(file.Fd())
}

func logTo(w io.Writer) func(string) {
	return func(line string) { _, _ = io.WriteString(w, line+"\n") }
}

// NewRootCommand builds the command tree. Running it with no subcommand creates an instance.
func NewRootCommand(version string) *cobra.Command {
	root := newCreateCommand("sidestep [branch]")
	root.Short = "Full-copy project instances for running agents"
	root.Long = "Copy the current project into ~/.sidestep/<project>/<name> (or add a git worktree with -w),\n" +
		"run its setup steps and open a shell there. create is the default command."
	root.Version = version
	create := newCreateCommand("create [branch]")
	root.AddCommand(
		create,
		newRemoveCommand(),
		newListCommand(),
		newShrinkCommand(),
		newCleanCommand(),
		newHerdrCommand(version),
	)
	return root
}

// fang's default handler styles errors even when stderr is a pipe, and capitalizes the first
// word, which turns "--worktree requires ..." into "--Worktree requires ...".
func handleError(w io.Writer, styles fang.Styles, err error) {
	if !isTerminal(os.Stderr) {
		fmt.Fprintln(w, err.Error())
		return
	}
	fmt.Fprintln(w, styles.ErrorHeader.String())
	fmt.Fprintln(w, styles.ErrorText.UnsetTransform().Render(err.Error()+"."))
	fmt.Fprintln(w)
}

// Execute runs the CLI and returns the exit code.
func Execute(version string) int {
	options := []fang.Option{fang.WithNotifySignal(os.Interrupt), fang.WithErrorHandler(handleError)}
	if version != "" {
		options = append(options, fang.WithVersion(version))
	}
	if err := fang.Execute(context.Background(), NewRootCommand(version), options...); err != nil {
		return 1
	}
	return 0
}
