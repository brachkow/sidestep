package cli

import (
	"fmt"
	"os"

	"github.com/brachkow/sidestep/internal/sidestep"
	"github.com/spf13/cobra"
)

func newHerdrCommand(version string) *cobra.Command {
	herdr := &cobra.Command{Use: "herdr", Short: "Integrate with the herdr terminal"}
	herdr.AddCommand(
		&cobra.Command{
			Use:   "install",
			Short: "Link the herdr plugin that prunes an instance when its workspace closes",
			Args:  cobra.NoArgs,
			RunE: func(cmd *cobra.Command, _ []string) error {
				launcher, err := sidestep.LauncherPath(os.Args[0])
				if err != nil {
					return err
				}
				pluginVersion := version
				if pluginVersion == "" {
					pluginVersion = "0.0.0"
				}
				if err := sidestep.InstallPlugin(sidestep.HookCommand(launcher), pluginVersion, logTo(cmd.ErrOrStderr())); err != nil {
					return err
				}
				fmt.Fprintln(cmd.OutOrStdout(), "Instances of closed herdr workspaces are now pruned automatically.")
				return nil
			},
		},
		&cobra.Command{
			Use:   "uninstall",
			Short: "Unlink the herdr plugin",
			Args:  cobra.NoArgs,
			RunE: func(cmd *cobra.Command, _ []string) error {
				return sidestep.UninstallPlugin(logTo(cmd.ErrOrStderr()))
			},
		},
		&cobra.Command{
			Use:   "prune",
			Short: "Prune the instance of a closed workspace (run by the herdr plugin)",
			Args:  cobra.NoArgs,
			RunE: func(cmd *cobra.Command, _ []string) error {
				result, err := sidestep.PruneClosedWorkspace(os.Getenv("HERDR_PLUGIN_EVENT_JSON"))
				if err != nil {
					return err
				}
				if result.Instance == nil {
					return nil
				}
				name := result.Instance.Name
				if result.Outcome == sidestep.PruneRemoved {
					fmt.Fprintf(cmd.ErrOrStderr(), "Moved %s to the Trash\n", name)
				}
				if result.Outcome == sidestep.PruneDirty {
					fmt.Fprintf(cmd.ErrOrStderr(), "Kept %s: uncommitted changes\n", name)
					sidestep.NotifyHerdr("sidestep kept an instance", name+" has uncommitted changes")
				}
				return nil
			},
		},
	)
	return herdr
}
