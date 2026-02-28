package cmd

import (
	"fmt"

	"github.com/fugue-labs/tbview/internal/output"
	"github.com/fugue-labs/tbview/internal/store"
	"github.com/spf13/cobra"
)

var taskTop int

var taskCmd = &cobra.Command{
	Use:   "task <task-id>",
	Short: "Show all submissions' performance on a specific task (requires sync)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		s, err := store.Load(store.DefaultDir(), dataset)
		if err != nil {
			return err
		}

		taskID := args[0]
		entries := s.TaskView(taskID)

		if len(entries) == 0 {
			return fmt.Errorf("no results found for task %q", taskID)
		}

		// Compute summary over all entries before truncating
		totalSubs := len(entries)
		solved := 0
		var sumRate float64
		for _, e := range entries {
			if e.NSuccesses > 0 {
				solved++
			}
			sumRate += e.Rate
		}
		avgRate := sumRate / float64(totalSubs)

		if taskTop > 0 && len(entries) > taskTop {
			entries = entries[:taskTop]
		}

		switch outputFormat() {
		case "json":
			return output.RenderJSON("task", dataset, map[string]interface{}{
				"task_id":     taskID,
				"entries":     entries,
				"total":       totalSubs,
				"solved":      solved,
				"avg_rate":    avgRate,
			})
		case "csv":
			headers := []string{"Agent", "Model", "Trials", "Successes", "Rate"}
			rows := make([][]string, len(entries))
			for i, e := range entries {
				rows[i] = []string{e.AgentDisplay, e.ModelDisplay, fmt.Sprintf("%d", e.NTrials), fmt.Sprintf("%d", e.NSuccesses), fmt.Sprintf("%.4f", e.Rate)}
			}
			return output.RenderCSV(headers, rows)
		default:
			fmt.Printf("Task: %s\n\n", taskID)
			headers := []string{"Agent", "Model", "Trials", "Successes", "Rate"}
			rows := make([][]string, len(entries))
			for i, e := range entries {
				rows[i] = []string{e.AgentDisplay, e.ModelDisplay, fmt.Sprintf("%d", e.NTrials), fmt.Sprintf("%d", e.NSuccesses), fmt.Sprintf("%.0f%%", e.Rate*100)}
			}
			output.RenderTable(headers, rows)

			fmt.Printf("\n%d/%d solved at least once | Avg rate: %.1f%%\n", solved, totalSubs, avgRate*100)
			return nil
		}
	},
}

func init() {
	taskCmd.Flags().IntVar(&taskTop, "top", 0, "Limit entries (0 = all)")
	rootCmd.AddCommand(taskCmd)
}
