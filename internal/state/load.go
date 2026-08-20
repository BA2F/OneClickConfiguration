package state

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/BA2F/OneClickConfiguration/internal/domain"
)

type PreviousRun struct {
	Dir    string
	System domain.System
	Plan   domain.Plan
	State  domain.RunState
}

func LoadRun(path string) (PreviousRun, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return PreviousRun{}, err
	}
	info, err := os.Stat(absolute)
	if err != nil || !info.IsDir() {
		return PreviousRun{}, fmt.Errorf("run directory not found: %s", absolute)
	}
	result := PreviousRun{Dir: absolute}
	for name, target := range map[string]any{
		"system.json":        &result.System,
		"resolved-plan.json": &result.Plan,
		"run-state.json":     &result.State,
	} {
		content, readErr := os.ReadFile(filepath.Join(absolute, name))
		if readErr != nil {
			return PreviousRun{}, fmt.Errorf("read %s: %w", name, readErr)
		}
		if decodeErr := json.Unmarshal(content, target); decodeErr != nil {
			return PreviousRun{}, fmt.Errorf("decode %s: %w", name, decodeErr)
		}
	}
	return result, nil
}
