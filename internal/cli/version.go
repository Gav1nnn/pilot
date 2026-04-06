package cli

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"
	"github.com/zhanggavin/pilot/internal/meta"
)

func newVersionCmd() *cobra.Command {
	var (
		shortOutput bool
		jsonOutput  bool
	)

	cmd := &cobra.Command{
		Use:   "version",
		Short: "Print build version information",
		RunE: func(cmd *cobra.Command, args []string) error {
			info := meta.BuildInfo()

			if shortOutput {
				fmt.Println(info.Version)
				return nil
			}

			if jsonOutput {
				raw, err := json.MarshalIndent(info, "", "  ")
				if err != nil {
					return err
				}
				fmt.Println(string(raw))
				return nil
			}

			fmt.Printf("pilot %s\n", info.Version)
			fmt.Printf("commit: %s\n", info.Commit)
			fmt.Printf("built:  %s\n", info.Date)
			fmt.Printf("go:     %s\n", info.Go)
			fmt.Printf("target: %s/%s\n", info.OS, info.Arch)
			return nil
		},
	}

	cmd.Flags().BoolVar(&shortOutput, "short", false, "print version only")
	cmd.Flags().BoolVar(&jsonOutput, "json", false, "print full build info as JSON")
	return cmd
}
