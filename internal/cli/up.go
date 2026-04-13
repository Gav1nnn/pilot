package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/zhanggavin/pilot/internal/bootstrap"
)

func newUpCmd(st *state) *cobra.Command {
	var (
		dryRun       bool
		jsonOutput   bool
		servicesOnly bool
		noServices   bool
		withSession  bool
		noSession    bool
		taskOverride string
	)

	cmd := &cobra.Command{
		Use:   "up",
		Short: "Bootstrap current project for local development",
		RunE: func(cmd *cobra.Command, args []string) error {
			if withSession && noSession {
				return fmt.Errorf("--session and --no-session cannot be used together")
			}
			if servicesOnly && noServices {
				return fmt.Errorf("--services-only and --no-services cannot be used together")
			}

			var sessionOverride *bool
			if withSession {
				value := true
				sessionOverride = &value
			} else if noSession {
				value := false
				sessionOverride = &value
			}

			options := bootstrap.Options{
				TaskOverride:    taskOverride,
				DryRun:          dryRun,
				ServicesOnly:    servicesOnly,
				DisableServices: noServices,
				SessionOverride: sessionOverride,
			}

			plan, err := bootstrap.BuildPlan(st.Cwd, st.Config, options)
			if err != nil {
				return err
			}

			for _, warning := range plan.Warnings {
				fmt.Fprintf(os.Stderr, "warning: %s\n", warning)
			}

			result, err := bootstrap.Execute(plan, st.Config, options, os.Stderr)
			if jsonOutput {
				raw, jsonErr := result.JSON()
				if jsonErr != nil {
					return jsonErr
				}
				fmt.Println(string(raw))
			}
			if err != nil {
				return err
			}
			return nil
		},
	}

	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "print planned actions without executing commands")
	cmd.Flags().BoolVar(&jsonOutput, "json", false, "print execution result as JSON")
	cmd.Flags().BoolVar(&servicesOnly, "services-only", false, "run checks and services only")
	cmd.Flags().BoolVar(&noServices, "no-services", false, "skip starting services")
	cmd.Flags().BoolVar(&withSession, "session", false, "force session startup")
	cmd.Flags().BoolVar(&noSession, "no-session", false, "disable session startup")
	cmd.Flags().StringVar(&taskOverride, "task", "", "override detected startup task with task name or command")
	return cmd
}
