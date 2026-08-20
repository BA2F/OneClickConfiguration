package planner

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/BA2F/OneClickConfiguration/internal/domain"
)

func Build(system domain.System, modules []domain.Module, selected []string) (domain.Plan, error) {
	byID := make(map[string]domain.Module, len(modules))
	provider := map[string]string{}
	for _, module := range modules {
		byID[module.ID] = module
		for _, capability := range module.Provides {
			if previous, exists := provider[capability]; exists && previous != module.ID {
				return domain.Plan{}, fmt.Errorf("capability %q has multiple providers: %s and %s", capability, previous, module.ID)
			}
			provider[capability] = module.ID
		}
	}

	requested := make(map[string]bool)
	for _, raw := range selected {
		id := strings.TrimSpace(raw)
		if id == "" {
			continue
		}
		if _, ok := byID[id]; !ok {
			return domain.Plan{}, fmt.Errorf("unknown module %q", id)
		}
		requested[id] = true
	}
	if len(requested) == 0 {
		return domain.Plan{}, fmt.Errorf("no modules selected")
	}

	resolveRequirement := func(value string) (string, bool) {
		if _, ok := byID[value]; ok {
			return value, true
		}
		id, ok := provider[value]
		return id, ok
	}

	var visit func(string) error
	visiting := map[string]bool{}
	visited := map[string]bool{}
	ordered := make([]string, 0)
	visit = func(id string) error {
		if visiting[id] {
			return fmt.Errorf("dependency cycle at %s", id)
		}
		if visited[id] {
			return nil
		}
		module := byID[id]
		visiting[id] = true
		for _, requirement := range module.Requires {
			dependency, ok := resolveRequirement(requirement)
			if !ok {
				return fmt.Errorf("%s requires unknown module or capability %q", id, requirement)
			}
			requested[dependency] = true
			if err := visit(dependency); err != nil {
				return err
			}
		}
		visiting[id] = false
		visited[id] = true
		ordered = append(ordered, id)
		return nil
	}

	ids := make([]string, 0, len(requested))
	for id := range requested {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool {
		left, right := byID[ids[i]].Order, byID[ids[j]].Order
		if left == 0 {
			left = 100
		}
		if right == 0 {
			right = 100
		}
		if left == right {
			return ids[i] < ids[j]
		}
		return left < right
	})
	for _, id := range ids {
		if err := visit(id); err != nil {
			return domain.Plan{}, err
		}
	}

	platform := system.PlatformKey()
	items := make([]domain.PlanItem, 0, len(ordered))
	warnings := make([]string, 0)
	for _, id := range ordered {
		module := byID[id]
		if !module.Supports(platform) {
			return domain.Plan{}, fmt.Errorf("module %s does not support %s", id, platform)
		}
		for _, conflict := range module.Conflicts {
			if requested[conflict] {
				return domain.Plan{}, fmt.Errorf("modules %s and %s conflict", id, conflict)
			}
		}
		adapter, ok := module.Adapter(platform)
		if !ok {
			return domain.Plan{}, fmt.Errorf("module %s has no adapter for %s", id, platform)
		}
		experimental := module.Experimental(platform)
		if experimental {
			warnings = append(warnings, fmt.Sprintf("%s is experimental on %s", module.Name, platform))
		}
		items = append(items, domain.PlanItem{
			Module:       module,
			Adapter:      filepath.Join(module.Dir, adapter),
			Experimental: experimental,
		})
	}

	selectedIDs := make([]string, 0, len(requested))
	for id := range requested {
		selectedIDs = append(selectedIDs, id)
	}
	sort.Strings(selectedIDs)
	return domain.Plan{CreatedAt: time.Now(), System: system, Selected: selectedIDs, Items: items, Warnings: warnings}, nil
}
