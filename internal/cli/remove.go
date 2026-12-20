package cli

import (
	"fmt"
	"strings"

	"github.com/brachkow/sidestep/internal/sidestep"
	"github.com/spf13/cobra"
)

func newRemoveCommand() *cobra.Command {
	var force bool
	command := &cobra.Command{
		Use:   "remove <name>",
		Short: "Move an instance to the Trash",
		Long:  "Move an instance to the Trash. name is the instance name as shown by list, e.g. myapp/fix-login.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]
			instances, err := sidestep.ListInstances()
			if err != nil {
				return err
			}
			var names []string
			for _, instance := range instances {
				names = append(names, instance.Name)
				if instance.Name != name {
					continue
				}
				outcome, err := sidestep.RemoveInstance(instance, force)
				if err != nil {
					return err
				}
				if outcome == sidestep.Dirty {
					return fmt.Errorf("%q has uncommitted changes, pass --force to remove it anyway", name)
				}
				fmt.Fprintf(cmd.ErrOrStderr(), "Moved %q to Trash.\n", name)
				return nil
			}
			available := strings.Join(names, ", ")
			if available == "" {
				available = "none"
			}
			return fmt.Errorf("no instance named %q. Available: %s", name, available)
		},
	}
	command.Flags().BoolVarP(&force, "force", "f", false, "remove even with uncommitted changes")
	return command
}
