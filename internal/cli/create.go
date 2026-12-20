package cli

import (
	"fmt"
	"os"

	"charm.land/lipgloss/v2"
	"github.com/brachkow/sidestep/internal/sidestep"
	"github.com/brachkow/sidestep/internal/ui"
	"github.com/spf13/cobra"
)

func newCreateCommand(use string) *cobra.Command {
	var worktree bool
	command := &cobra.Command{
		Use:   use,
		Short: "Copy the project into the sidestep home and run setup (default command)",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			branch := ""
			if len(args) == 1 {
				branch = args[0]
			}
			return runCreate(cmd, branch, worktree)
		},
	}
	command.Flags().BoolVarP(&worktree, "worktree", "w", false, "use a git worktree instead of a full copy")
	return command
}

func runCreate(cmd *cobra.Command, branch string, worktree bool) error {
	stderr := cmd.ErrOrStderr()
	options := sidestep.CreateOptions{Branch: branch, Worktree: worktree, Log: logTo(stderr), SetupOutput: stderr}
	var bar *ui.ProgressBar
	if isTerminal(stderr) {
		bar = ui.NewProgressBar(func(text string) { _, _ = lipgloss.Fprint(stderr, text) }, nil)
		options.OnCopyProgress = bar.Update
	}
	root, err := os.Getwd()
	if err != nil {
		return err
	}
	result, err := sidestep.CreateInstance(root, options)
	if err != nil {
		if bar != nil {
			bar.Clear()
		}
		return err
	}
	if failed := len(result.FailedSteps()); failed > 0 {
		fmt.Fprintf(stderr, "%d setup step(s) failed — instance kept, fix manually.\n", failed)
	}
	fmt.Fprintln(cmd.OutOrStdout(), result.Path)
	return openInstance(cmd, result)
}

// Inside herdr the instance gets its own workspace, linked so closing it prunes the instance.
// Inside Rex it gets its own session, and the app switches to it. Elsewhere an interactive run drops into a shell in the instance.
func openInstance(cmd *cobra.Command, result sidestep.CreateResult) error {
	if sidestep.IsInsideHerdr() {
		return openHerdrWorkspace(cmd, result)
	}
	if sidestep.IsInsideRex() {
		openRexSession(cmd, result)
		return nil
	}
	openShellIfInteractive(cmd, result)
	return nil
}

func openHerdrWorkspace(cmd *cobra.Command, result sidestep.CreateResult) error {
	workspace, ok := sidestep.OpenHerdrWorkspace(result.ShortName, result.Path)
	if !ok {
		fmt.Fprintln(cmd.ErrOrStderr(), "Could not open herdr workspace.")
		openShellIfInteractive(cmd, result)
		return nil
	}
	if workspace.WorkspaceID == "" {
		return nil
	}
	return sidestep.LinkWorkspace(workspace.WorkspaceID, result.Name)
}

func openRexSession(cmd *cobra.Command, result sidestep.CreateResult) {
	session, ok := sidestep.OpenRexSession(result.Name, result.Path)
	if !ok {
		fmt.Fprintln(cmd.ErrOrStderr(), "Could not open Rex session.")
		openShellIfInteractive(cmd, result)
		return
	}
	if !sidestep.FocusRexSession(session.ID) {
		fmt.Fprintf(cmd.ErrOrStderr(), "Opened Rex session %s, but Rex did not switch to it. Rex apps refuse to switch sessions while Remote Control is off.\n", result.Name)
	}
}

func openShellIfInteractive(cmd *cobra.Command, result sidestep.CreateResult) {
	if isTerminal(cmd.OutOrStdout()) {
		sidestep.OpenShell(result.Path)
	}
}
