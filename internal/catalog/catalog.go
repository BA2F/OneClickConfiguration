package catalog

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"

	"github.com/BA2F/OneClickConfiguration/internal/domain"
)

func FindDataDir(explicit string) (string, error) {
	candidates := []string{explicit, os.Getenv("OCC_DATA_DIR")}
	if cwd, err := os.Getwd(); err == nil {
		candidates = append(candidates, cwd)
	}
	if executable, err := os.Executable(); err == nil {
		dir := filepath.Dir(executable)
		candidates = append(candidates, dir, filepath.Dir(dir))
	}
	for _, candidate := range candidates {
		if candidate == "" {
			continue
		}
		absolute, err := filepath.Abs(candidate)
		if err != nil {
			continue
		}
		if info, err := os.Stat(filepath.Join(absolute, "modules")); err == nil && info.IsDir() {
			return absolute, nil
		}
	}
	return "", fmt.Errorf("cannot locate data directory containing modules/; use --data-dir")
}

func Load(dataDir string) ([]domain.Module, error) {
	root := filepath.Join(dataDir, "modules")
	modules := make([]domain.Module, 0)
	seen := map[string]string{}
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || entry.Name() != "module.json" {
			return nil
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		var module domain.Module
		if err := json.Unmarshal(content, &module); err != nil {
			return fmt.Errorf("parse %s: %w", path, err)
		}
		module.Dir = filepath.Dir(path)
		if err := validate(module); err != nil {
			return fmt.Errorf("validate %s: %w", path, err)
		}
		if previous, ok := seen[module.ID]; ok {
			return fmt.Errorf("duplicate module id %q in %s and %s", module.ID, previous, path)
		}
		seen[module.ID] = path
		modules = append(modules, module)
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(modules, func(i, j int) bool {
		if modules[i].Category == modules[j].Category {
			return modules[i].Name < modules[j].Name
		}
		return modules[i].Category < modules[j].Category
	})
	if len(modules) == 0 {
		return nil, fmt.Errorf("no module.json files found in %s", root)
	}
	return modules, nil
}

func validate(module domain.Module) error {
	if module.Schema != 1 {
		return fmt.Errorf("unsupported schema %d", module.Schema)
	}
	if module.ID == "" || module.Name == "" || module.Category == "" {
		return fmt.Errorf("id, name and category are required")
	}
	if len(module.Platforms) == 0 || len(module.Adapters) == 0 {
		return fmt.Errorf("platforms and adapters are required")
	}
	if module.FailurePolicy != "" && module.FailurePolicy != "recoverable" && module.FailurePolicy != "fatal" {
		return fmt.Errorf("failure_policy must be recoverable or fatal")
	}
	return nil
}
