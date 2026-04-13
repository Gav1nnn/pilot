package cli

import (
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/spf13/cobra"
	"github.com/zhanggavin/pilot/internal/discover"
	"github.com/zhanggavin/pilot/internal/history"
	"github.com/zhanggavin/pilot/internal/runner"
	"github.com/zhanggavin/pilot/internal/ui"
	"github.com/zhanggavin/pilot/internal/workflow"
)

func newOpenCmd(st *state) *cobra.Command {
	var (
		shellMode bool
		execCmd   string
		withTmux  bool
		scanDepth int
		printOnly bool
	)

	cmd := &cobra.Command{
		Use:   "open [query]",
		Short: "Find a project directory and open it",
		Args:  cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			query := strings.TrimSpace(strings.Join(args, " "))
			usageStore, _ := history.Load()
			projects, err := discover.DiscoverProjects(st.Config, st.Cwd, scanDepth)
			if err != nil {
				return err
			}
			if len(projects) == 0 {
				return fmt.Errorf("no project found in roots: %v", st.Config.ProjectRoots)
			}

			matches := discover.FilterProjects(projects, query)
			if len(matches) == 0 {
				return fmt.Errorf("no project matched query: %q", query)
			}

			slices.SortStableFunc(matches, func(a, b discover.Project) int {
				as := projectRankScore(query, a, usageStore)
				bs := projectRankScore(query, b, usageStore)
				if as != bs {
					if as > bs {
						return -1
					}
					return 1
				}
				if a.Name != b.Name {
					return strings.Compare(a.Name, b.Name)
				}
				return strings.Compare(a.Path, b.Path)
			})

			project, err := chooseProject(matches)
			if err != nil {
				return err
			}
			_ = history.RecordProject(project.Path)

			if execCmd != "" {
				return runner.RunInDir(execCmd, project.Path)
			}
			if withTmux {
				return workflow.StartSession(st.Config, project.Path, project.Name)
			}
			if shellMode {
				return runner.OpenShell(project.Path)
			}
			if printOnly {
				fmt.Println(project.Path)
				return nil
			}
			fmt.Fprintf(os.Stderr, "Selected project: %s\n", project.Path)
			return nil
		},
	}

	cmd.Flags().BoolVar(&shellMode, "shell", false, "open a subshell in selected project")
	cmd.Flags().StringVar(&execCmd, "exec", "", "run a command in selected project")
	cmd.Flags().BoolVar(&withTmux, "session", false, "start project session for selected project")
	cmd.Flags().IntVar(&scanDepth, "depth", 4, "max recursive depth while scanning project roots")
	cmd.Flags().BoolVar(&printOnly, "print", true, "print selected project path (default true)")

	return cmd
}

func projectRankScore(query string, project discover.Project, usageStore history.Store) int {
	score := 0
	entry, ok := usageStore.ProjectUsage(project.Path)
	if ok {
		score += usageScore(entry)
	}
	score += matchScore(query, project.Name+" "+project.Path)

	switch project.Source {
	case "cwd":
		score += 20
	case "zoxide":
		score += 10
	}
	return score
}

func chooseProject(projects []discover.Project) (discover.Project, error) {
	if len(projects) == 1 {
		return projects[0], nil
	}
	options := make([]string, 0, len(projects))
	for _, p := range projects {
		options = append(options, fmt.Sprintf("%s (%s)", p.Path, p.Source))
	}
	idx, err := ui.PickOne("Multiple projects matched:", options)
	if err != nil {
		return discover.Project{}, err
	}
	return projects[idx], nil
}
