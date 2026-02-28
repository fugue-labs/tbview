package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var (
	jsonOutput bool
	csvOutput  bool
	dataset    string
	noCache    bool
)

var rootCmd = &cobra.Command{
	Use:           "tbview",
	Short:         "Query the Terminal-Bench leaderboard from the command line",
	Long:          "tbview is a read-only CLI for querying Terminal-Bench leaderboard data.\nLeaderboard data is fetched from tbench.ai. Detailed per-task data is\ndownloaded from HuggingFace via 'tbview sync'.",
	SilenceUsage:  true,
	SilenceErrors: true,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		if jsonOutput && csvOutput {
			return fmt.Errorf("--json and --csv are mutually exclusive")
		}
		return nil
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().BoolVar(&jsonOutput, "json", false, "Output as JSON")
	rootCmd.PersistentFlags().BoolVar(&csvOutput, "csv", false, "Output as CSV")
	rootCmd.PersistentFlags().StringVar(&dataset, "dataset", "terminal-bench@2.0", "Dataset filter")
	rootCmd.PersistentFlags().BoolVar(&noCache, "no-cache", false, "Bypass local cache")
}

func outputFormat() string {
	if jsonOutput {
		return "json"
	}
	if csvOutput {
		return "csv"
	}
	return "table"
}
