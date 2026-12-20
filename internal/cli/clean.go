package cli

import (
	"fmt"
	"io"

	"github.com/brachkow/sidestep/internal/sidestep"
	"github.com/brachkow/sidestep/internal/ui"
	"github.com/spf13/cobra"
)

// Variables so tests can answer the checklist and pretend to have a terminal.
var (
	selectInstancesToClean = ui.SelectInstancesToClean
	cleanIsInteractive     = func(cmd *cobra.Command) bool {
		return isTerminal(cmd.InOrStdin()) && isTerminal(cmd.OutOrStdout())
	}
)

func reportPlan(w io.Writer, candidates []ui.CleanCandidate, force bool) []ui.CleanCandidate {
	var removable []ui.CleanCandidate
	for _, candidate := range candidates {
		if force || !candidate.Dirty {
			removable = append(removable, candidate)
			fmt.Fprintf(w, "Would move %q to Trash.\n", candidate.Instance.Name)
		}
	}
	for _, candidate := range candidates {
		if !force && candidate.Dirty {
			fmt.Fprintf(w, "Would skip %q — uncommitted changes (use --force).\n", candidate.Instance.Name)
		}
	}
	return removable
}

func removeAll(w io.Writer, candidates []ui.CleanCandidate) error {
	for _, candidate := range candidates {
		// A dirty instance is only here because the user checked it, so it goes with force.
		outcome, err := sidestep.RemoveInstance(candidate.Instance, candidate.Dirty)
		if err != nil {
			return err
		}
		reports := map[sidestep.RemoveOutcome]string{
			sidestep.Removed: "Moved %q to Trash.\n",
			sidestep.Dirty:   "Skipped %q — uncommitted changes (use --force).\n",
		}
		fmt.Fprintf(w, reports[outcome], candidate.Instance.Name)
	}
	return nil
}

// chooseCandidates never removes unprompted: without a terminal and without --yes it prints the
// plan and reports ok=false.
func chooseCandidates(cmd *cobra.Command, candidates []ui.CleanCandidate, force, yes bool) ([]ui.CleanCandidate, bool, error) {
	stderr := cmd.ErrOrStderr()
	if yes {
		return reportPlan(stderr, candidates, force), true, nil
	}
	if !cleanIsInteractive(cmd) {
		reportPlan(stderr, candidates, force)
		return nil, false, nil
	}
	return selectInstancesToClean(candidates, force)
}

func newCleanCommand() *cobra.Command {
	var force, yes bool
	command := &cobra.Command{
		Use:   "clean",
		Short: "Pick instances to remove from a checklist",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			stderr := cmd.ErrOrStderr()
			instances, err := sidestep.ListInstances()
			if err != nil {
				return err
			}
			if len(instances) == 0 {
				fmt.Fprintln(stderr, "No instances to remove.")
				return nil
			}
			candidates := make([]ui.CleanCandidate, 0, len(instances))
			for _, instance := range instances {
				dirty := sidestep.PreviewRemoval(instance, false) == sidestep.Dirty
				candidates = append(candidates, ui.CleanCandidate{Instance: instance, Dirty: dirty})
			}
			selected, ok, err := chooseCandidates(cmd, candidates, force, yes)
			if err != nil {
				return err
			}
			if !ok {
				fmt.Fprintln(stderr, "Aborted — nothing was removed.")
				return nil
			}
			if len(selected) == 0 {
				fmt.Fprintln(stderr, "Nothing to remove.")
				return nil
			}
			return removeAll(stderr, selected)
		},
	}
	command.Flags().BoolVarP(&force, "force", "f", false, "preselect instances with uncommitted changes")
	command.Flags().BoolVarP(&yes, "yes", "y", false, "skip the checklist and remove every candidate")
	return command
}
