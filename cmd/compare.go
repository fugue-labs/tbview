package cmd

import (
	"fmt"
	"sort"
	"strings"

	"github.com/fugue-labs/tbview/internal/output"
	"github.com/fugue-labs/tbview/internal/store"
	"github.com/spf13/cobra"
)

var compareTop int

var compareCmd = &cobra.Command{
	Use:   "compare <task1,task2,...>",
	Short: "Compare submissions across multiple tasks (requires sync)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		s, err := store.Load(store.DefaultDir(), dataset)
		if err != nil {
			return err
		}

		taskIDs := strings.Split(args[0], ",")
		for i := range taskIDs {
			taskIDs[i] = strings.TrimSpace(taskIDs[i])
		}

		// Build matrix: for each task, get rates per submission
		type subKey struct{ agent, model, ad, md string }
		matrix := map[subKey]map[string]float64{}

		for _, tid := range taskIDs {
			entries := s.TaskView(tid)
			for _, e := range entries {
				k := subKey{e.Agent, e.Model, e.AgentDisplay, e.ModelDisplay}
				if matrix[k] == nil {
					matrix[k] = map[string]float64{}
				}
				matrix[k][tid] = e.Rate
			}
		}

		type entry struct {
			key   subKey
			avg   float64
			rates map[string]float64
		}
		var entries []entry
		for k, rates := range matrix {
			var sum float64
			for _, tid := range taskIDs {
				sum += rates[tid]
			}
			entries = append(entries, entry{key: k, avg: sum / float64(len(taskIDs)), rates: rates})
		}
		sort.Slice(entries, func(i, j int) bool { return entries[i].avg > entries[j].avg })

		if compareTop > 0 && len(entries) > compareTop {
			entries = entries[:compareTop]
		}

		switch outputFormat() {
		case "json":
			type jsonEntry struct {
				Agent string             `json:"agent"`
				Model string             `json:"model"`
				Avg   float64            `json:"avg"`
				Tasks map[string]float64 `json:"tasks"`
			}
			data := make([]jsonEntry, len(entries))
			for i, e := range entries {
				data[i] = jsonEntry{Agent: e.key.ad, Model: e.key.md, Avg: e.avg, Tasks: e.rates}
			}
			return output.RenderJSON("compare", dataset, map[string]interface{}{"task_ids": taskIDs, "entries": data})
		case "csv":
			headers := append([]string{"Agent", "Model"}, taskIDs...)
			headers = append(headers, "Avg")
			rows := make([][]string, len(entries))
			for i, e := range entries {
				row := []string{e.key.ad, e.key.md}
				for _, tid := range taskIDs {
					row = append(row, fmt.Sprintf("%.4f", e.rates[tid]))
				}
				row = append(row, fmt.Sprintf("%.4f", e.avg))
				rows[i] = row
			}
			return output.RenderCSV(headers, rows)
		default:
			headers := append([]string{"Agent", "Model"}, taskIDs...)
			headers = append(headers, "Avg")
			rows := make([][]string, len(entries))
			for i, e := range entries {
				row := []string{e.key.ad, e.key.md}
				for _, tid := range taskIDs {
					row = append(row, fmt.Sprintf("%.0f%%", e.rates[tid]*100))
				}
				row = append(row, fmt.Sprintf("%.0f%%", e.avg*100))
				rows[i] = row
			}
			output.RenderTable(headers, rows)
			return nil
		}
	},
}

func init() {
	compareCmd.Flags().IntVar(&compareTop, "top", 10, "Number of top entries to show")
	rootCmd.AddCommand(compareCmd)
}
