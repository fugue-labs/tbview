package store

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type Trial struct {
	Agent        string  `json:"agent"`
	Model        string  `json:"model"`
	AgentDisplay string  `json:"agent_display"`
	ModelDisplay string  `json:"model_display"`
	Task         string  `json:"task"`
	Resolved     bool    `json:"resolved"`
	Reward       float64 `json:"reward"`
	InputTokens  int64   `json:"input_tokens"`
	OutputTokens int64   `json:"output_tokens"`
	CostUSD      float64 `json:"cost_usd"`
	StartedAt    string  `json:"started_at"`
	FinishedAt   string  `json:"finished_at"`
}

type Store struct {
	Trials    []Trial   `json:"trials"`
	SyncedAt  time.Time `json:"synced_at"`
	Dataset   string    `json:"dataset"`
}

func DefaultDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".cache", "tbview")
}

func IndexPath(dir, dataset string) string {
	safe := strings.ReplaceAll(dataset, "@", "-")
	safe = strings.ReplaceAll(safe, "/", "-")
	return filepath.Join(dir, "index-"+safe+".json")
}

func Load(dir, dataset string) (*Store, error) {
	path := IndexPath(dir, dataset)
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("no local data found. Run 'tbview sync' first to download trial data from HuggingFace")
	}
	var s Store
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("corrupt index file: %w", err)
	}
	return &s, nil
}

func Save(dir string, s *Store) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	path := IndexPath(dir, s.Dataset)
	data, err := json.Marshal(s)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// Query helpers

type SubmissionKey struct {
	Agent string
	Model string
}

type TaskStats struct {
	Task       string
	NTrials    int
	NSuccesses int
	Rate       float64
}

type SubmissionSummary struct {
	Agent        string
	Model        string
	AgentDisplay string
	ModelDisplay string
	Tasks        []TaskStats
	Accuracy     float64
	NTasks       int
	NTrials      int
}

func (s *Store) Submissions() []SubmissionKey {
	seen := map[SubmissionKey]bool{}
	var keys []SubmissionKey
	for _, t := range s.Trials {
		k := SubmissionKey{t.Agent, t.Model}
		if !seen[k] {
			seen[k] = true
			keys = append(keys, k)
		}
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].Agent != keys[j].Agent {
			return keys[i].Agent < keys[j].Agent
		}
		return keys[i].Model < keys[j].Model
	})
	return keys
}

func (s *Store) TaskList() []string {
	seen := map[string]bool{}
	var tasks []string
	for _, t := range s.Trials {
		if !seen[t.Task] {
			seen[t.Task] = true
			tasks = append(tasks, t.Task)
		}
	}
	sort.Strings(tasks)
	return tasks
}

func (s *Store) SubmissionDetail(agent, model string) *SubmissionSummary {
	agentL := strings.ToLower(agent)
	modelL := strings.ToLower(model)

	taskMap := map[string]*TaskStats{}
	var agentDisplay, modelDisplay string

	for _, t := range s.Trials {
		if !strings.Contains(strings.ToLower(t.Agent), agentL) {
			continue
		}
		if model != "" && !strings.Contains(strings.ToLower(t.Model), modelL) {
			continue
		}
		if agentDisplay == "" {
			agentDisplay = t.AgentDisplay
			modelDisplay = t.ModelDisplay
		}
		ts, ok := taskMap[t.Task]
		if !ok {
			ts = &TaskStats{Task: t.Task}
			taskMap[t.Task] = ts
		}
		ts.NTrials++
		if t.Resolved {
			ts.NSuccesses++
		}
	}

	if len(taskMap) == 0 {
		return nil
	}

	var tasks []TaskStats
	var sumRate float64
	var totalTrials int
	for _, ts := range taskMap {
		if ts.NTrials > 0 {
			ts.Rate = float64(ts.NSuccesses) / float64(ts.NTrials)
		}
		sumRate += ts.Rate
		totalTrials += ts.NTrials
		tasks = append(tasks, *ts)
	}
	sort.Slice(tasks, func(i, j int) bool { return tasks[i].Task < tasks[j].Task })

	return &SubmissionSummary{
		Agent:        agent,
		Model:        model,
		AgentDisplay: agentDisplay,
		ModelDisplay: modelDisplay,
		Tasks:        tasks,
		Accuracy:     sumRate / float64(len(tasks)),
		NTasks:       len(tasks),
		NTrials:      totalTrials,
	}
}

type TaskViewEntry struct {
	Agent        string
	Model        string
	AgentDisplay string
	ModelDisplay string
	NTrials      int
	NSuccesses   int
	Rate         float64
}

func (s *Store) TaskView(taskID string) []TaskViewEntry {
	type key struct{ a, m string }
	grouped := map[key]*TaskViewEntry{}

	for _, t := range s.Trials {
		if t.Task != taskID {
			continue
		}
		k := key{t.Agent, t.Model}
		e, ok := grouped[k]
		if !ok {
			e = &TaskViewEntry{
				Agent:        t.Agent,
				Model:        t.Model,
				AgentDisplay: t.AgentDisplay,
				ModelDisplay: t.ModelDisplay,
			}
			grouped[k] = e
		}
		e.NTrials++
		if t.Resolved {
			e.NSuccesses++
		}
	}

	var entries []TaskViewEntry
	for _, e := range grouped {
		if e.NTrials > 0 {
			e.Rate = float64(e.NSuccesses) / float64(e.NTrials)
		}
		entries = append(entries, *e)
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Rate > entries[j].Rate })
	return entries
}

type GlobalStats struct {
	NSubmissions int
	NTrials      int
	NTasks       int
	NAgents      int
	NModels      int
}

func (s *Store) Stats() GlobalStats {
	agents := map[string]bool{}
	models := map[string]bool{}
	tasks := map[string]bool{}
	subs := map[SubmissionKey]bool{}

	for _, t := range s.Trials {
		agents[t.Agent] = true
		models[t.Model] = true
		tasks[t.Task] = true
		subs[SubmissionKey{t.Agent, t.Model}] = true
	}

	return GlobalStats{
		NSubmissions: len(subs),
		NTrials:      len(s.Trials),
		NTasks:       len(tasks),
		NAgents:      len(agents),
		NModels:      len(models),
	}
}

type TaskDifficulty struct {
	Task    string
	AvgRate float64
	NSubs   int
}

func (s *Store) TaskDifficulties() []TaskDifficulty {
	// Group by (agent, model, task) -> success rate
	type key struct{ a, m, t string }
	trialCounts := map[key][2]int{} // [successes, total]

	for _, t := range s.Trials {
		k := key{t.Agent, t.Model, t.Task}
		v := trialCounts[k]
		v[1]++
		if t.Resolved {
			v[0]++
		}
		trialCounts[k] = v
	}

	// Per task: average rate across submissions
	type taskAgg struct {
		sumRate float64
		nSubs   int
	}
	taskMap := map[string]*taskAgg{}
	seen := map[string]map[string]bool{} // task -> set of "agent__model"

	for k, v := range trialCounts {
		subKey := k.a + "__" + k.m
		if seen[k.t] == nil {
			seen[k.t] = map[string]bool{}
		}
		if seen[k.t][subKey] {
			continue
		}
		seen[k.t][subKey] = true

		ta, ok := taskMap[k.t]
		if !ok {
			ta = &taskAgg{}
			taskMap[k.t] = ta
		}
		ta.sumRate += float64(v[0]) / float64(v[1])
		ta.nSubs++
	}

	var result []TaskDifficulty
	for task, ta := range taskMap {
		result = append(result, TaskDifficulty{
			Task:    task,
			AvgRate: ta.sumRate / float64(ta.nSubs),
			NSubs:   ta.nSubs,
		})
	}
	sort.Slice(result, func(i, j int) bool { return result[i].AvgRate < result[j].AvgRate })
	return result
}

type ModelAvg struct {
	Model       string
	AvgAccuracy float64
	NAgents     int
}

func (s *Store) ModelAverages() []ModelAvg {
	// Per (agent, model) -> average task rate
	type subKey struct{ a, m string }
	type taskKey struct {
		a, m, t string
	}
	trialCounts := map[taskKey][2]int{}

	for _, t := range s.Trials {
		k := taskKey{t.Agent, t.Model, t.Task}
		v := trialCounts[k]
		v[1]++
		if t.Resolved {
			v[0]++
		}
		trialCounts[k] = v
	}

	// Per submission: mean task rate
	subTasks := map[subKey][]float64{}
	for k, v := range trialCounts {
		sk := subKey{k.a, k.m}
		subTasks[sk] = append(subTasks[sk], float64(v[0])/float64(v[1]))
	}

	subAccuracy := map[subKey]float64{}
	for sk, rates := range subTasks {
		var sum float64
		for _, r := range rates {
			sum += r
		}
		subAccuracy[sk] = sum / float64(len(rates))
	}

	// Per model: mean accuracy across agents
	modelSums := map[string]struct {
		sum float64
		n   int
	}{}
	for sk, acc := range subAccuracy {
		v := modelSums[sk.m]
		v.sum += acc
		v.n++
		modelSums[sk.m] = v
	}

	var result []ModelAvg
	for model, v := range modelSums {
		result = append(result, ModelAvg{
			Model:       model,
			AvgAccuracy: v.sum / float64(v.n),
			NAgents:     v.n,
		})
	}
	sort.Slice(result, func(i, j int) bool { return result[i].AvgAccuracy > result[j].AvgAccuracy })
	return result
}
