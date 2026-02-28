package cmd

import (
	"fmt"

	"github.com/fugue-labs/tbview/internal/hf"
	"github.com/fugue-labs/tbview/internal/store"
	"github.com/spf13/cobra"
)

var syncCmd = &cobra.Command{
	Use:   "sync",
	Short: "Download trial data from HuggingFace",
	Long:  "Downloads per-task trial results from the harborframework/terminal-bench-2-leaderboard\ndataset on HuggingFace. Required for submission, task, compare, tasks, and stats commands.",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Printf("Syncing trial data for %s from HuggingFace...\n", dataset)

		s, err := hf.Sync(dataset, func(p hf.Progress) {
			if p.Total > 0 {
				fmt.Printf("\r  %s [%d/%d, %d errors]", p.Status, p.Done, p.Total, p.Errors)
			} else {
				fmt.Printf("\r  %s", p.Status)
			}
		})
		if err != nil {
			return err
		}

		fmt.Println()

		dir := store.DefaultDir()
		if err := store.Save(dir, s); err != nil {
			return fmt.Errorf("saving index: %w", err)
		}

		fmt.Printf("Saved %d trials to %s\n", len(s.Trials), store.IndexPath(dir, dataset))
		return nil
	},
}

func init() {
	rootCmd.AddCommand(syncCmd)
}
