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
)

func newRunCmd(st *state) *cobra.Command {
	var dryRun bool

	cmd := &cobra.Command{
		Use:   "run [query]",
		Short: "Discover and run project tasks",
		Args:  cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			usageStore, _ := history.Load()
			tasks, err := discover.DiscoverTasks(st.Cwd, st.Config)
			if err != nil {
				return err
			}
			if len(tasks) == 0 {
				return fmt.Errorf("no tasks discovered (Taskfile/Makefile/package.json/justfile/README/.pilot.yaml)")
			}

			query := strings.TrimSpace(strings.Join(args, " "))
			matches := discover.FilterTasks(tasks, query)
			if len(matches) == 0 {
				return fmt.Errorf("no task matched query: %q", query)
			}

			slices.SortStableFunc(matches, func(a, b discover.Task) int {
				as := taskRankScore(st.Cwd, query, a, usageStore)
				bs := taskRankScore(st.Cwd, query, b, usageStore)
				if as != bs {
					if as > bs {
						return -1
					}
					return 1
				}
				if a.Name != b.Name {
					return strings.Compare(a.Name, b.Name)
				}
				return strings.Compare(a.Command, b.Command)
			})

			task, err := chooseTask(matches)
			if err != nil {
				return err
			}
			_ = history.RecordTask(st.Cwd, task.Name)

			fmt.Fprintf(os.Stderr, "Running %s [%s]\n", task.Name, task.Command)
			if dryRun {
				return nil
			}
			return runner.RunInDir(task.Command, st.Cwd)
		},
	}

	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "print chosen task without executing")
	return cmd
}

func taskRankScore(cwd, query string, task discover.Task, usageStore history.Store) int {
	score := matchScore(query, task.Name+" "+task.Command)
	entry, ok := usageStore.TaskUsage(cwd, task.Name)
	if ok {
		score += usageScore(entry)
	}
	if task.Source == "config" {
		score += 8
	}
	return score
}

func chooseTask(tasks []discover.Task) (discover.Task, error) {
	if len(tasks) == 1 {
		return tasks[0], nil
	}
	options := make([]string, 0, len(tasks))
	for _, t := range tasks {
		options = append(options, fmt.Sprintf("%s [%s] (%s)", t.Name, t.Command, t.Source))
	}
	idx, err := ui.PickOne("Multiple tasks matched:", options)
	if err != nil {
		return discover.Task{}, err
	}
	return tasks[idx], nil
}
