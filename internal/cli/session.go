package cli

import (
	"github.com/spf13/cobra"
	"github.com/zhanggavin/pilot/internal/workflow"
)

func newSessionCmd(st *state) *cobra.Command {
	var name string

	cmd := &cobra.Command{
		Use:   "session",
		Short: "Start or attach a project session",
		RunE: func(cmd *cobra.Command, args []string) error {
			return workflow.StartSession(st.Config, st.Cwd, name)
		},
	}

	cmd.Flags().StringVar(&name, "name", "", "session name (default: current directory name)")
	return cmd
}
