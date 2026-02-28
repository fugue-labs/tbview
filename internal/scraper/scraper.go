package scraper

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

const baseURL = "https://www.tbench.ai"

type LeaderboardEntry struct {
	Agent             string   `json:"agent"`
	Model             []string `json:"model"`
	AgentOrganization string   `json:"agentOrganization"`
	ModelOrganization []string `json:"modelOrganization"`
	Date              string   `json:"date"`
	Accuracy          float64  `json:"accuracy"`
	StdErr            float64  `json:"stderr"`
	IntegrationMethod string   `json:"integrationMethod"`
	AgentURL          string   `json:"agentUrl"`
	Verified          bool     `json:"verified"`
	AgentName         string   `json:"agentName"`
	AgentVersion      string   `json:"agentVersion"`
	ModelNames        []string `json:"modelNames"`
	ModelProviders    []string `json:"modelProviders"`
	Key               string   `json:"key"`
}

const userAgent = "tbview/1.0 (https://github.com/fugue-labs/tbview)"

func FetchLeaderboard(dataset string) ([]LeaderboardEntry, error) {
	path := datasetToPath(dataset)
	url := baseURL + path

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("RSC", "1")
	req.Header.Set("Next-Url", path)
	req.Header.Set("User-Agent", userAgent)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetching leaderboard: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("unexpected status %d from %s", resp.StatusCode, url)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}

	return parseRSCPayload(body)
}

func parseRSCPayload(data []byte) ([]LeaderboardEntry, error) {
	text := string(data)

	// Find "rows":[...] in the RSC flight data
	idx := 0
	needle := `"rows":[`
	for {
		pos := strings.Index(text[idx:], needle)
		if pos < 0 {
			return nil, fmt.Errorf("could not find leaderboard data in response")
		}
		idx += pos

		// Start from the [ after "rows":
		start := idx + len(`"rows":`)
		end, ok := findMatchingBracket(text, start)
		if !ok {
			idx += len(needle)
			continue
		}

		var entries []LeaderboardEntry
		if err := json.Unmarshal([]byte(text[start:end+1]), &entries); err != nil {
			idx += len(needle)
			continue
		}

		if len(entries) > 0 {
			return entries, nil
		}
		idx += len(needle)
	}
}

func findMatchingBracket(s string, start int) (int, bool) {
	if start >= len(s) || s[start] != '[' {
		return 0, false
	}
	depth := 0
	inString := false
	escape := false
	for i := start; i < len(s); i++ {
		ch := s[i]
		if escape {
			escape = false
			continue
		}
		if ch == '\\' && inString {
			escape = true
			continue
		}
		if ch == '"' {
			inString = !inString
			continue
		}
		if inString {
			continue
		}
		if ch == '[' {
			depth++
		} else if ch == ']' {
			depth--
			if depth == 0 {
				return i, true
			}
		}
	}
	return 0, false
}

func datasetToPath(dataset string) string {
	// Convert "terminal-bench@2.0" to "/leaderboard/terminal-bench/2.0"
	name := "terminal-bench"
	version := "2.0"
	for i, ch := range dataset {
		if ch == '@' {
			name = dataset[:i]
			version = dataset[i+1:]
			break
		}
	}
	return "/leaderboard/" + name + "/" + version
}
