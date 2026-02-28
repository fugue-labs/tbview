package cmd

import (
	"fmt"
	"sort"

	"github.com/fugue-labs/tbview/internal/output"
	"github.com/fugue-labs/tbview/internal/store"
	"github.com/spf13/cobra"
)

var (
	subSort         string
	subFailuresOnly bool
)

var submissionCmd = &cobra.Command{
	Use:   "submission <agent> [model]",
	Short: "Show per-task breakdown for a submission (requires sync)",
	Args:  cobra.RangeArgs(1, 2),
	RunE: func(cmd *cobra.Command, args []string) error {
		s, err := store.Load(store.DefaultDir(), dataset)
		if err != nil {
			return err
		}

		agent := args[0]
		model := ""
		if len(args) > 1 {
			model = args[1]
		}

		detail := s.SubmissionDetail(agent, model)
		if detail == nil {
			return fmt.Errorf("no matching submission found for agent=%q model=%q", agent, model)
		}

		tasks := detail.Tasks

		if subFailuresOnly {
			var filtered []store.TaskStats
			for _, t := range tasks {
				if t.Rate < 1.0 {
					filtered = append(filtered, t)
				}
			}
			tasks = filtered
		}

		switch subSort {
		case "rate":
			sort.Slice(tasks, func(i, j int) bool { return tasks[i].Rate > tasks[j].Rate })
		case "successes":
			sort.Slice(tasks, func(i, j int) bool { return tasks[i].NSuccesses > tasks[j].NSuccesses })
		}

		switch outputFormat() {
		case "json":
			data := map[string]interface{}{
				"agent":    detail.AgentDisplay,
				"model":    detail.ModelDisplay,
				"accuracy": detail.Accuracy,
				"tasks":    tasks,
			}
			return output.RenderJSON("submission", dataset, data)
		case "csv":
			headers := []string{"Task", "Trials", "Successes", "Rate"}
			rows := make([][]string, len(tasks))
			for i, t := range tasks {
				rows[i] = []string{t.Task, fmt.Sprintf("%d", t.NTrials), fmt.Sprintf("%d", t.NSuccesses), fmt.Sprintf("%.4f", t.Rate)}
			}
			return output.RenderCSV(headers, rows)
		default:
			fmt.Printf("Submission: %s / %s (accuracy: %.1f%%)\n\n", detail.AgentDisplay, detail.ModelDisplay, detail.Accuracy*100)
			headers := []string{"Task", "Trials", "Successes", "Rate"}
			rows := make([][]string, len(tasks))
			for i, t := range tasks {
				rows[i] = []string{t.Task, fmt.Sprintf("%d", t.NTrials), fmt.Sprintf("%d", t.NSuccesses), fmt.Sprintf("%.0f%%", t.Rate*100)}
			}
			output.RenderTable(headers, rows)
			return nil
		}
	},
}

func init() {
	submissionCmd.Flags().StringVar(&subSort, "sort", "task", "Sort by: task, rate, successes")
	submissionCmd.Flags().BoolVar(&subFailuresOnly, "failures-only", false, "Show only tasks with failures")
	rootCmd.AddCommand(submissionCmd)
}
