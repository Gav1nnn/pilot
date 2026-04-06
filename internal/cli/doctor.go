package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/zhanggavin/pilot/internal/doctor"
)

func newDoctorCmd(st *state) *cobra.Command {
	return &cobra.Command{
		Use:   "doctor",
		Short: "Check current workspace readiness",
		RunE: func(cmd *cobra.Command, args []string) error {
			results, ok := doctor.Run(st.Config, st.Cwd)
			for _, result := range results {
				status := "OK"
				if !result.OK {
					status = "FAIL"
				}
				fmt.Printf("%-6s %-32s %s\n", status, result.Name, result.Detail)
			}
			if !ok {
				return fmt.Errorf("doctor checks failed")
			}
			return nil
		},
	}
}
