package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/zhanggavin/pilot/internal/config"
)

func newInitCmd(st *state) *cobra.Command {
	var force bool
	cmd := &cobra.Command{
		Use:   "init",
		Short: "Create a .pilot.yaml in current directory",
		RunE: func(cmd *cobra.Command, args []string) error {
			target := config.LocalConfigPath(st.Cwd)
			if _, err := os.Stat(target); err == nil && !force {
				return fmt.Errorf("%s already exists (use --force to overwrite)", target)
			}
			if err := os.WriteFile(target, config.ExampleLocalConfig(), 0o644); err != nil {
				return err
			}
			fmt.Printf("created %s\n", target)
			return nil
		},
	}
	cmd.Flags().BoolVar(&force, "force", false, "overwrite existing .pilot.yaml")
	return cmd
}
