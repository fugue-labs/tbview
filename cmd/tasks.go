package cmd

import (
	"fmt"
	"strings"

	"github.com/fugue-labs/tbview/internal/output"
	"github.com/fugue-labs/tbview/internal/store"
	"github.com/spf13/cobra"
)

var tasksSearch string

var tasksCmd = &cobra.Command{
	Use:   "tasks",
	Short: "List all task IDs (requires sync)",
	RunE: func(cmd *cobra.Command, args []string) error {
		s, err := store.Load(store.DefaultDir(), dataset)
		if err != nil {
			return err
		}

		tasks := s.TaskList()

		if tasksSearch != "" {
			var filtered []string
			for _, t := range tasks {
				if strings.Contains(strings.ToLower(t), strings.ToLower(tasksSearch)) {
					filtered = append(filtered, t)
				}
			}
			tasks = filtered
		}

		switch outputFormat() {
		case "json":
			return output.RenderJSON("tasks", dataset, tasks)
		case "csv":
			headers := []string{"TaskID"}
			rows := make([][]string, len(tasks))
			for i, t := range tasks {
				rows[i] = []string{t}
			}
			return output.RenderCSV(headers, rows)
		default:
			for _, t := range tasks {
				fmt.Println(t)
			}
			fmt.Printf("\n%d tasks\n", len(tasks))
			return nil
		}
	},
}

func init() {
	tasksCmd.Flags().StringVar(&tasksSearch, "search", "", "Filter tasks by substring")
	rootCmd.AddCommand(tasksCmd)
}
