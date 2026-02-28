# tbview

A command-line tool for querying [Terminal-Bench](https://tbench.ai) leaderboard and benchmark data.

Terminal-Bench is a benchmark for evaluating AI coding agents on real-world software engineering tasks. tbview provides fast access to leaderboard rankings and per-task trial results from the terminal.

## Install

```bash
go install github.com/fugue-labs/tbview@latest
```

Or build from source:

```bash
git clone https://github.com/fugue-labs/tbview.git
cd tbview
go build -o tbview .
```

## Quick Start

```bash
# Show the current leaderboard (live from tbench.ai)
tbview leaderboard

# Download detailed trial data from HuggingFace (one-time, takes a few minutes)
tbview sync

# Explore the data
tbview stats
tbview submission Droid
tbview task chess-best-move
tbview compare chess-best-move,git-leak-recovery
```

## Commands

### `tbview leaderboard`

Show ranked leaderboard from tbench.ai. No sync required.

```bash
tbview leaderboard              # Top 20 by accuracy
tbview leaderboard --top 10     # Top 10
tbview leaderboard --agent droid --model gpt   # Filter by substring
tbview leaderboard --sort date  # Sort by: accuracy, agent, model, date
```

### `tbview sync`

Download per-task trial results from the [HuggingFace dataset](https://huggingface.co/datasets/harborframework/terminal-bench-2-leaderboard). Required before using the commands below.

```bash
tbview sync
```

Data is stored locally at `~/.cache/tbview/`.

### `tbview stats`

Show aggregate statistics: submission counts, hardest/easiest tasks, model averages.

```bash
tbview stats
tbview stats --top 20   # Show top 20 in each list
```

### `tbview submission <agent> [model]`

Per-task breakdown for a submission. Agent/model matching is case-insensitive substring.

```bash
tbview submission ClaudeCode
tbview submission Droid GPT-5.3-Codex
tbview submission Terminus --sort rate
tbview submission Judy --failures-only
```

### `tbview task <task-id>`

All submissions' performance on a specific task.

```bash
tbview task chess-best-move
tbview task extract-elf --top 5
```

### `tbview compare <task1,task2,...>`

Compare submissions across multiple tasks in a matrix view.

```bash
tbview compare chess-best-move,git-leak-recovery
tbview compare chess-best-move,extract-elf,crack-7z-hash --top 5
```

### `tbview tasks`

List all task IDs in the dataset.

```bash
tbview tasks
tbview tasks --search kernel
```

## Output Formats

All commands support three output formats:

```bash
tbview leaderboard              # Terminal table (default)
tbview leaderboard --json       # JSON with envelope
tbview leaderboard --csv        # CSV to stdout
```

JSON output wraps data in an envelope:

```json
{
  "command": "leaderboard",
  "dataset": "terminal-bench@2.0",
  "generated_at": "2026-02-28T01:00:00Z",
  "data": [...]
}
```

Pipe JSON through `jq` for extraction:

```bash
tbview leaderboard --json | jq '.data[] | select(.accuracy > 0.7) | {agent, accuracy}'
tbview stats --json | jq '.data.hardest[:5]'
```

## Global Flags

| Flag | Description | Default |
|------|-------------|---------|
| `--json` | Output as JSON | off |
| `--csv` | Output as CSV | off |
| `--dataset` | Dataset version | `terminal-bench@2.0` |
| `--no-cache` | Bypass 5-minute local cache | off |

## Data Sources

- **Leaderboard**: Fetched live from [tbench.ai](https://tbench.ai)
- **Trial data**: Downloaded from [HuggingFace](https://huggingface.co/datasets/harborframework/terminal-bench-2-leaderboard)

## License

MIT
