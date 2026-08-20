package state

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/BA2F/OneClickConfiguration/internal/domain"
)

type Store struct {
	Root    string
	RunDir  string
	LogsDir string
	State   domain.RunState
	System  domain.System
	Plan    domain.Plan
}

func New(system domain.System, selected []string, plan domain.Plan) (*Store, error) {
	root, err := stateRoot(system.TargetHome)
	if err != nil {
		return nil, err
	}
	runID := fmt.Sprintf("%s-%d", time.Now().Format("20060102-150405"), os.Getpid())
	runDir := filepath.Join(root, "runs", runID)
	logsDir := filepath.Join(runDir, "logs")
	for _, dir := range []string{logsDir, filepath.Join(runDir, "errors"), filepath.Join(runDir, "results"), filepath.Join(runDir, "backups"), filepath.Join(runDir, "changes")} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return nil, fmt.Errorf("create run directory: %w", err)
		}
	}
	now := time.Now()
	store := &Store{
		Root:    root,
		RunDir:  runDir,
		LogsDir: logsDir,
		State: domain.RunState{
			RunID:     runID,
			StartedAt: now,
			UpdatedAt: now,
			Modules:   map[string]domain.ModuleState{},
		},
		System: system,
		Plan:   plan,
	}
	for _, item := range plan.Items {
		store.State.Modules[item.Module.ID] = domain.ModuleState{ID: item.Module.ID, Status: domain.StatusPending}
	}
	if err := store.WriteJSON("system.json", system); err != nil {
		return nil, err
	}
	if err := store.WriteJSON("selection.json", selected); err != nil {
		return nil, err
	}
	if err := store.WriteJSON("resolved-plan.json", plan); err != nil {
		return nil, err
	}
	if err := store.WriteJSON(filepath.Join("changes", "manifest.json"), []any{}); err != nil {
		return nil, err
	}
	if err := store.SaveState(); err != nil {
		return nil, err
	}
	return store, nil
}

func (s *Store) SetModule(module domain.ModuleState) error {
	s.State.Modules[module.ID] = module
	s.State.UpdatedAt = time.Now()
	return s.SaveState()
}

func (s *Store) Complete() error {
	s.State.Completed = true
	s.State.UpdatedAt = time.Now()
	if err := s.SaveState(); err != nil {
		return err
	}
	return s.WriteReports()
}

func (s *Store) WriteError(module domain.ModuleState) error {
	return s.WriteJSON(filepath.Join("errors", module.ID+".json"), module)
}

func (s *Store) SaveState() error {
	return s.WriteJSON("run-state.json", s.State)
}

func (s *Store) WriteJSON(name string, value any) error {
	content, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return fmt.Errorf("encode %s: %w", name, err)
	}
	content = append(content, '\n')
	return atomicWrite(filepath.Join(s.RunDir, name), content, 0o600)
}

func (s *Store) LogPath(moduleID string) string {
	return filepath.Join(s.LogsDir, moduleID+".log")
}

func atomicWrite(path string, content []byte, mode os.FileMode) error {
	temp, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	tempName := temp.Name()
	defer os.Remove(tempName)
	if err := temp.Chmod(mode); err != nil {
		temp.Close()
		return err
	}
	if _, err := temp.Write(content); err != nil {
		temp.Close()
		return err
	}
	if err := temp.Sync(); err != nil {
		temp.Close()
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	return os.Rename(tempName, path)
}

func stateRoot(home string) (string, error) {
	if value := os.Getenv("OCC_STATE_DIR"); value != "" {
		return filepath.Abs(value)
	}
	if runtime.GOOS == "darwin" {
		return filepath.Join(home, "Library", "Application Support", "OneClickConfiguration", "state"), nil
	}
	if value := os.Getenv("XDG_STATE_HOME"); value != "" {
		return filepath.Join(value, "oneclickconfiguration"), nil
	}
	return filepath.Join(home, ".local", "state", "oneclickconfiguration"), nil
}
