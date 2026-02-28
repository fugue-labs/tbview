package cmd

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/fugue-labs/tbview/internal/cache"
	"github.com/fugue-labs/tbview/internal/output"
	"github.com/fugue-labs/tbview/internal/scraper"
	"github.com/spf13/cobra"
)

var (
	lbTop   int
	lbSort  string
	lbModel string
	lbAgent string
)

var leaderboardCmd = &cobra.Command{
	Use:     "leaderboard",
	Aliases: []string{"lb"},
	Short:   "Show ranked leaderboard from tbench.ai",
	RunE: func(cmd *cobra.Command, args []string) error {
		cacheKey := cache.Key("leaderboard", dataset)

		var entries []scraper.LeaderboardEntry

		if !noCache {
			c, err := cache.New(cache.DefaultDir(), 5*time.Minute)
			if err == nil && c.Get(cacheKey, &entries) {
				entries = filterAndSortEntries(entries)
				return renderLeaderboard(entries)
			}
		}

		entries, err := scraper.FetchLeaderboard(dataset)
		if err != nil {
			return err
		}

		if !noCache {
			if c, err := cache.New(cache.DefaultDir(), 5*time.Minute); err == nil {
				c.Set(cacheKey, entries)
			}
		}

		entries = filterAndSortEntries(entries)
		return renderLeaderboard(entries)
	},
}

func filterAndSortEntries(entries []scraper.LeaderboardEntry) []scraper.LeaderboardEntry {
	if lbAgent != "" || lbModel != "" {
		var filtered []scraper.LeaderboardEntry
		for _, e := range entries {
			if lbAgent != "" && !strings.Contains(strings.ToLower(e.Agent), strings.ToLower(lbAgent)) {
				continue
			}
			if lbModel != "" {
				modelStr := strings.ToLower(strings.Join(e.Model, " "))
				if !strings.Contains(modelStr, strings.ToLower(lbModel)) {
					continue
				}
			}
			filtered = append(filtered, e)
		}
		entries = filtered
	}

	switch lbSort {
	case "agent":
		sort.Slice(entries, func(i, j int) bool {
			return strings.ToLower(entries[i].Agent) < strings.ToLower(entries[j].Agent)
		})
	case "model":
		sort.Slice(entries, func(i, j int) bool {
			return strings.ToLower(strings.Join(entries[i].Model, "+")) < strings.ToLower(strings.Join(entries[j].Model, "+"))
		})
	case "date":
		sort.Slice(entries, func(i, j int) bool {
			return entries[i].Date > entries[j].Date
		})
	default: // "accuracy"
		sort.Slice(entries, func(i, j int) bool {
			return entries[i].Accuracy > entries[j].Accuracy
		})
	}

	if lbTop > 0 && len(entries) > lbTop {
		entries = entries[:lbTop]
	}
	return entries
}

func renderLeaderboard(entries []scraper.LeaderboardEntry) error {
	switch outputFormat() {
	case "json":
		return output.RenderJSON("leaderboard", dataset, entries)
	case "csv":
		headers := []string{"Rank", "Agent", "Model", "Accuracy", "StdErr", "Date", "Verified"}
		rows := make([][]string, len(entries))
		for i, e := range entries {
			rows[i] = []string{
				fmt.Sprintf("%d", i+1),
				e.Agent,
				strings.Join(e.Model, "+"),
				fmt.Sprintf("%.4f", e.Accuracy),
				fmt.Sprintf("%.4f", e.StdErr),
				e.Date,
				fmt.Sprintf("%v", e.Verified),
			}
		}
		return output.RenderCSV(headers, rows)
	default:
		headers := []string{"Rank", "Agent", "Model", "Accuracy", "±SE", "Date"}
		rows := make([][]string, len(entries))
		for i, e := range entries {
			rows[i] = []string{
				fmt.Sprintf("%d", i+1),
				e.Agent,
				strings.Join(e.Model, "+"),
				fmt.Sprintf("%.1f%%", e.Accuracy*100),
				fmt.Sprintf("%.1f%%", e.StdErr*100),
				e.Date,
			}
		}
		output.RenderTable(headers, rows)
		return nil
	}
}

func init() {
	leaderboardCmd.Flags().IntVar(&lbTop, "top", 20, "Number of entries to show (0 = all)")
	leaderboardCmd.Flags().StringVar(&lbSort, "sort", "accuracy", "Sort by: accuracy, agent, model, date")
	leaderboardCmd.Flags().StringVar(&lbModel, "model", "", "Filter by model name (substring)")
	leaderboardCmd.Flags().StringVar(&lbAgent, "agent", "", "Filter by agent name (substring)")
	rootCmd.AddCommand(leaderboardCmd)
}
