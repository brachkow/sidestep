package cli

import (
	"errors"
	"fmt"

	"github.com/brachkow/sidestep/internal/sidestep"
	"github.com/brachkow/sidestep/internal/ui"
	"github.com/spf13/cobra"
)

const noInstances = "No instances. Run `sidestep create` to make one."

func newListCommand() *cobra.Command {
	var interactive bool
	command := &cobra.Command{
		Use:   "list",
		Short: "List instances",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if interactive && !isTerminal(cmd.OutOrStdout()) {
				return errors.New("--interactive requires a TTY")
			}
			instances, err := sidestep.ListInstances()
			if err != nil {
				return err
			}
			if len(instances) == 0 {
				fmt.Fprintln(cmd.OutOrStdout(), noInstances)
				return nil
			}
			if interactive {
				return runInteractiveList(instances)
			}
			for _, instance := range instances {
				fmt.Fprintf(cmd.OutOrStdout(), "%s\t%s\t%s\n", instance.Name, instance.CreatedAt.Format("2006-01-02 15:04"), instance.Path)
			}
			return nil
		},
	}
	command.Flags().BoolVarP(&interactive, "interactive", "i", false, "interactive UI with open/remove actions")
	return command
}

func runInteractiveList(instances []sidestep.Instance) error {
	openPath, err := ui.RunInstanceList(instances, sidestep.RemoveInstance)
	if err != nil {
		return err
	}
	if openPath != "" {
		sidestep.OpenShell(openPath)
	}
	return nil
}
