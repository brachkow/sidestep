package cli

import (
	"fmt"

	"github.com/brachkow/sidestep/internal/sidestep"
	"github.com/dustin/go-humanize"
	"github.com/spf13/cobra"
)

func count(value int, singular, plural string) string {
	if value == 1 {
		return fmt.Sprintf("%d %s", value, singular)
	}
	return fmt.Sprintf("%d %s", value, plural)
}

func newShrinkCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "shrink",
		Short: "Move dependency and build directories in every instance to the Trash",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			stderr := cmd.ErrOrStderr()
			instances, err := sidestep.ListInstances()
			if err != nil {
				return err
			}
			if len(instances) == 0 {
				fmt.Fprintln(stderr, "No instances to shrink.")
				return nil
			}
			result, err := sidestep.ShrinkInstances(instances, logTo(stderr))
			if err != nil {
				return err
			}
			if len(result.Targets) == 0 {
				fmt.Fprintln(stderr, "Nothing to shrink.")
				return nil
			}
			touched := map[string]bool{}
			for _, target := range result.Targets {
				touched[target.Instance.Name] = true
			}
			fmt.Fprintf(stderr, "Freed %s from %s across %s.\n",
				humanize.Bytes(uint64(result.Bytes)),
				count(len(result.Targets), "directory", "directories"),
				count(len(touched), "instance", "instances"))
			return nil
		},
	}
}
