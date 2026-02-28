package hf

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/fugue-labs/tbview/internal/store"
)

const (
	repoID    = "harborframework/terminal-bench-2-leaderboard"
	apiBase   = "https://huggingface.co/api/datasets/" + repoID
	rawBase   = "https://huggingface.co/datasets/" + repoID + "/resolve/main"
	userAgent = "tbview/1.0 (https://github.com/fugue-labs/tbview)"
)

type treeEntry struct {
	Type string `json:"type"`
	Path string `json:"path"`
}

type resultJSON struct {
	TaskName  string `json:"task_name"`
	TrialName string `json:"trial_name"`
	AgentInfo struct {
		Name    string `json:"name"`
		Version string `json:"version"`
		Model   struct {
			Name     string `json:"name"`
			Provider string `json:"provider"`
		} `json:"model_info"`
	} `json:"agent_info"`
	AgentResult *struct {
		InputTokens  int64   `json:"n_input_tokens"`
		OutputTokens int64   `json:"n_output_tokens"`
		CostUSD      float64 `json:"cost_usd"`
	} `json:"agent_result"`
	VerifierResult *struct {
		Rewards struct {
			Reward float64 `json:"reward"`
		} `json:"rewards"`
	} `json:"verifier_result"`
	StartedAt  string `json:"started_at"`
	FinishedAt string `json:"finished_at"`
}

type Progress struct {
	Total  int
	Done   int
	Errors int
	Status string
}

// Sync downloads trial results from HuggingFace and builds a local store.
// Strategy: level-by-level traversal (submission → job → task → result.json)
func Sync(dataset string, progressFn func(Progress)) (*store.Store, error) {
	version := "2.0"
	if parts := strings.SplitN(dataset, "@", 2); len(parts) == 2 {
		version = parts[1]
	}

	basePath := "submissions/terminal-bench/" + version
	progress := Progress{Status: "Listing submissions..."}
	report := func() {
		if progressFn != nil {
			progressFn(progress)
		}
	}
	report()

	// Step 1: List submission directories (Agent__Model)
	submissions, err := listTree(basePath)
	if err != nil {
		return nil, fmt.Errorf("listing submissions: %w", err)
	}

	var submDirs []string
	for _, e := range submissions {
		if e.Type == "directory" {
			submDirs = append(submDirs, e.Path)
		}
	}
	if len(submDirs) == 0 {
		return nil, fmt.Errorf("no submissions found for dataset %s", dataset)
	}

	progress.Status = fmt.Sprintf("Found %d submissions. Discovering trials...", len(submDirs))
	report()

	// Step 2: For each submission, download metadata.yaml and discover job dirs → task dirs → result.json paths
	type submInfo struct {
		dir          string
		agent, model string
		agentDisplay string
		modelDisplay string
		resultPaths  []string
	}

	var allSubs []submInfo
	for i, sd := range submDirs {
		dirName := sd[strings.LastIndex(sd, "/")+1:]
		parts := strings.SplitN(dirName, "__", 2)
		if len(parts) != 2 {
			continue
		}
		agent, model := parts[0], parts[1]

		progress.Status = fmt.Sprintf("Scanning submission %d/%d: %s / %s...", i+1, len(submDirs), agent, model)
		report()

		// Download metadata.yaml
		agentDisplay, modelDisplay := agent, model
		metaData, err := downloadFile(sd + "/metadata.yaml")
		if err == nil {
			ad, md := parseMetadataSimple(metaData)
			if ad != "" {
				agentDisplay = ad
			}
			if md != "" {
				modelDisplay = md
			}
		}

		// List job timestamp dirs
		jobEntries, err := listTree(sd)
		if err != nil {
			continue
		}

		var resultPaths []string
		for _, je := range jobEntries {
			if je.Type != "directory" {
				continue
			}

			// List task dirs within this job
			taskEntries, err := listTree(je.Path)
			if err != nil {
				continue
			}

			for _, te := range taskEntries {
				if te.Type != "directory" {
					continue
				}
				// Only include task dirs (task__hash format), skip agent/ verifier/ etc.
				teName := te.Path[strings.LastIndex(te.Path, "/")+1:]
				if !strings.Contains(teName, "__") {
					continue
				}
				resultPaths = append(resultPaths, te.Path+"/result.json")
			}
		}

		allSubs = append(allSubs, submInfo{
			dir:          sd,
			agent:        agent,
			model:        model,
			agentDisplay: agentDisplay,
			modelDisplay: modelDisplay,
			resultPaths:  resultPaths,
		})
	}

	// Count total results
	totalResults := 0
	for _, si := range allSubs {
		totalResults += len(si.resultPaths)
	}

	progress.Total = totalResults
	progress.Done = 0
	progress.Status = fmt.Sprintf("Downloading %d trial results...", totalResults)
	report()

	// Step 3: Download all result.json files concurrently (limited concurrency + retries)
	var mu sync.Mutex
	var trials []store.Trial
	sem := make(chan struct{}, 8)
	var wg sync.WaitGroup

	for _, si := range allSubs {
		for _, rp := range si.resultPaths {
			wg.Add(1)
			go func(path string, info submInfo) {
				defer wg.Done()
				sem <- struct{}{}
				defer func() { <-sem }()

				data, dlErr := downloadFileRetry(path, 3)

				mu.Lock()
				progress.Done++
				if dlErr != nil {
					progress.Errors++
					if progress.Done%100 == 0 {
						report()
					}
					mu.Unlock()
					return
				}
				if progress.Done%100 == 0 {
					report()
				}
				mu.Unlock()

				trial, parseErr := parseResultDirect(data, info.agent, info.model, info.agentDisplay, info.modelDisplay)
				if parseErr != nil {
					mu.Lock()
					progress.Errors++
					mu.Unlock()
					return
				}

				mu.Lock()
				trials = append(trials, *trial)
				mu.Unlock()
			}(rp, si)
		}
	}

	wg.Wait()

	progress.Status = fmt.Sprintf("Done. %d trials synced, %d errors.", len(trials), progress.Errors)
	report()

	return &store.Store{
		Trials:   trials,
		SyncedAt: time.Now().UTC(),
		Dataset:  dataset,
	}, nil
}

func parseResultDirect(data []byte, agent, model, agentDisplay, modelDisplay string) (*store.Trial, error) {
	var r resultJSON
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, err
	}

	resolved := false
	reward := 0.0
	if r.VerifierResult != nil {
		reward = r.VerifierResult.Rewards.Reward
		resolved = reward >= 1.0
	}

	var inputTokens, outputTokens int64
	var costUSD float64
	if r.AgentResult != nil {
		inputTokens = r.AgentResult.InputTokens
		outputTokens = r.AgentResult.OutputTokens
		costUSD = r.AgentResult.CostUSD
	}

	return &store.Trial{
		Agent:        agent,
		Model:        model,
		AgentDisplay: agentDisplay,
		ModelDisplay: modelDisplay,
		Task:         r.TaskName,
		Resolved:     resolved,
		Reward:       reward,
		InputTokens:  inputTokens,
		OutputTokens: outputTokens,
		CostUSD:      costUSD,
		StartedAt:    r.StartedAt,
		FinishedAt:   r.FinishedAt,
	}, nil
}

func parseMetadataSimple(data []byte) (agentDisplay, modelDisplay string) {
	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "agent_display_name:") {
			agentDisplay = strings.Trim(strings.TrimPrefix(trimmed, "agent_display_name:"), " \"'")
		}
		if strings.HasPrefix(trimmed, "model_display_name:") {
			modelDisplay = strings.Trim(strings.TrimPrefix(trimmed, "model_display_name:"), " \"'")
		}
	}
	return
}

func listTree(path string) ([]treeEntry, error) {
	url := fmt.Sprintf("%s/tree/main/%s", apiBase, path)
	data, err := httpGet(url)
	if err != nil {
		return nil, err
	}
	var entries []treeEntry
	if err := json.Unmarshal(data, &entries); err != nil {
		return nil, fmt.Errorf("parsing tree response: %w", err)
	}
	return entries, nil
}

func downloadFile(path string) ([]byte, error) {
	url := fmt.Sprintf("%s/%s", rawBase, path)
	return httpGet(url)
}

func downloadFileRetry(path string, maxRetries int) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt <= maxRetries; attempt++ {
		data, err := downloadFile(path)
		if err == nil {
			return data, nil
		}
		lastErr = err
		if attempt < maxRetries {
			time.Sleep(time.Duration(attempt+1) * 500 * time.Millisecond)
		}
	}
	return nil, lastErr
}

func httpGet(url string) ([]byte, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("HTTP %d for %s", resp.StatusCode, url)
	}
	return io.ReadAll(resp.Body)
}
