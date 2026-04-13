package cli

import (
	"os"

	"github.com/spf13/cobra"
	"github.com/zhanggavin/pilot/internal/config"
)

type state struct {
	Cwd        string
	ConfigPath string
	Config     config.Config
}

func NewRootCmd() *cobra.Command {
	st := &state{}

	rootCmd := &cobra.Command{
		Use:           "pilot",
		Short:         "A workspace orchestrator CLI for dev flow",
		SilenceUsage:  true,
		SilenceErrors: true,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			cwd, err := os.Getwd()
			if err != nil {
				return err
			}
			st.Cwd = cwd

			if skipConfigLoad(cmd) {
				return nil
			}

			cfg, _, err := config.Load(cwd, st.ConfigPath)
			if err != nil {
				return err
			}
			st.Config = cfg
			return nil
		},
	}

	rootCmd.PersistentFlags().StringVar(&st.ConfigPath, "config", "", "config path (default: auto detect .pilot.yaml + global)")

	rootCmd.AddCommand(newOpenCmd(st))
	rootCmd.AddCommand(newRunCmd(st))
	rootCmd.AddCommand(newUpCmd(st))
	rootCmd.AddCommand(newSessionCmd(st))
	rootCmd.AddCommand(newDoctorCmd(st))
	rootCmd.AddCommand(newInitCmd(st))
	rootCmd.AddCommand(newVersionCmd())

	return rootCmd
}

func skipConfigLoad(cmd *cobra.Command) bool {
	for current := cmd; current != nil; current = current.Parent() {
		switch current.Name() {
		case "version", "completion", "help":
			return true
		}
	}
	return false
}
