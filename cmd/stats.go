package cmd

import (
	"fmt"

	"github.com/fugue-labs/tbview/internal/output"
	"github.com/fugue-labs/tbview/internal/store"
	"github.com/spf13/cobra"
)

var statsTop int

var statsCmd = &cobra.Command{
	Use:   "stats",
	Short: "Show aggregate statistics (requires sync)",
	RunE: func(cmd *cobra.Command, args []string) error {
		s, err := store.Load(store.DefaultDir(), dataset)
		if err != nil {
			return err
		}

		global := s.Stats()
		difficulties := s.TaskDifficulties()
		modelAvgs := s.ModelAverages()

		hardest := difficulties
		if len(hardest) > statsTop {
			hardest = hardest[:statsTop]
		}

		easiest := make([]store.TaskDifficulty, len(difficulties))
		copy(easiest, difficulties)
		for i, j := 0, len(easiest)-1; i < j; i, j = i+1, j-1 {
			easiest[i], easiest[j] = easiest[j], easiest[i]
		}
		if len(easiest) > statsTop {
			easiest = easiest[:statsTop]
		}

		topModels := modelAvgs
		if len(topModels) > statsTop {
			topModels = topModels[:statsTop]
		}

		switch outputFormat() {
		case "json":
			data := map[string]interface{}{
				"global":       global,
				"hardest":      hardest,
				"easiest":      easiest,
				"model_avgs":   topModels,
				"synced_at":    s.SyncedAt,
			}
			return output.RenderJSON("stats", dataset, data)
		default:
			fmt.Printf("Dataset: %s (synced %s)\n\n", s.Dataset, s.SyncedAt.Format("2006-01-02 15:04"))
			fmt.Printf("  Submissions:  %d\n", global.NSubmissions)
			fmt.Printf("  Trials:       %d\n", global.NTrials)
			fmt.Printf("  Tasks:        %d\n", global.NTasks)
			fmt.Printf("  Agents:       %d\n", global.NAgents)
			fmt.Printf("  Models:       %d\n\n", global.NModels)

			fmt.Printf("Hardest Tasks (top %d)\n", len(hardest))
			hHeaders := []string{"Task", "Avg Rate", "Subs"}
			hRows := make([][]string, len(hardest))
			for i, t := range hardest {
				hRows[i] = []string{t.Task, fmt.Sprintf("%.1f%%", t.AvgRate*100), fmt.Sprintf("%d", t.NSubs)}
			}
			output.RenderTable(hHeaders, hRows)

			fmt.Printf("\nEasiest Tasks (top %d)\n", len(easiest))
			eRows := make([][]string, len(easiest))
			for i, t := range easiest {
				eRows[i] = []string{t.Task, fmt.Sprintf("%.1f%%", t.AvgRate*100), fmt.Sprintf("%d", t.NSubs)}
			}
			output.RenderTable(hHeaders, eRows)

			fmt.Printf("\nModel Averages (top %d)\n", len(topModels))
			mHeaders := []string{"Model", "Avg Accuracy", "Agents"}
			mRows := make([][]string, len(topModels))
			for i, m := range topModels {
				mRows[i] = []string{m.Model, fmt.Sprintf("%.1f%%", m.AvgAccuracy*100), fmt.Sprintf("%d", m.NAgents)}
			}
			output.RenderTable(mHeaders, mRows)
			return nil
		}
	},
}

func init() {
	statsCmd.Flags().IntVar(&statsTop, "top", 10, "Number of top entries for each list")
	rootCmd.AddCommand(statsCmd)
}
