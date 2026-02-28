package output

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

type JSONEnvelope struct {
	Command     string      `json:"command"`
	Dataset     string      `json:"dataset"`
	GeneratedAt string      `json:"generated_at"`
	Data        interface{} `json:"data"`
}

func RenderJSON(command, dataset string, data interface{}) error {
	env := JSONEnvelope{
		Command:     command,
		Dataset:     dataset,
		GeneratedAt: time.Now().UTC().Format(time.RFC3339),
		Data:        data,
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(env); err != nil {
		return fmt.Errorf("encoding JSON: %w", err)
	}
	return nil
}
