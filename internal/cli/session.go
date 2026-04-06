package cli

import (
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/zhanggavin/pilot/internal/runner"
	"github.com/zhanggavin/pilot/internal/session"
)

func newSessionCmd(st *state) *cobra.Command {
	var name string

	cmd := &cobra.Command{
		Use:   "session",
		Short: "Start or attach a project session",
		RunE: func(cmd *cobra.Command, args []string) error {
			if st.Config.Session.Command != "" {
				return runner.RunInDir(st.Config.Session.Command, st.Cwd)
			}
			sessionName := name
			if sessionName == "" {
				sessionName = filepath.Base(st.Cwd)
			}
			return session.Start(sessionName, st.Cwd)
		},
	}

	cmd.Flags().StringVar(&name, "name", "", "session name (default: current directory name)")
	return cmd
}
