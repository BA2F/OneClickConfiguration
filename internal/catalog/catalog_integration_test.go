package catalog_test

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/BA2F/OneClickConfiguration/internal/catalog"
	"github.com/BA2F/OneClickConfiguration/internal/domain"
	"github.com/BA2F/OneClickConfiguration/internal/planner"
)

func TestRepositoryCatalogBuildsDefaultPlanForEveryPlatform(t *testing.T) {
	_, sourceFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate test source")
	}
	dataDir := filepath.Clean(filepath.Join(filepath.Dir(sourceFile), "..", ".."))
	modules, err := catalog.Load(dataDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, module := range modules {
		for platform, relative := range module.Adapters {
			path := filepath.Join(module.Dir, relative)
			if info, err := os.Stat(path); err != nil || !info.Mode().IsRegular() {
				t.Errorf("%s adapter for %s is missing: %s", module.ID, platform, path)
			}
		}
		for _, relative := range module.Assets {
			if _, err := os.Stat(filepath.Join(dataDir, "assets", relative)); err != nil {
				t.Errorf("%s asset is missing: %s", module.ID, relative)
			}
		}
	}

	platforms := []domain.System{
		{OS: "linux", Distro: "arch", Arch: "amd64"},
		{OS: "linux", Distro: "debian", Version: "13", Codename: "trixie", Arch: "amd64"},
		{OS: "linux", Distro: "ubuntu", Version: "24.04", Codename: "noble", Arch: "amd64"},
		{OS: "linux", Distro: "fedora", Version: "43", Arch: "amd64"},
		{OS: "darwin", Distro: "macos", Arch: "arm64"},
	}
	for _, system := range platforms {
		var defaults []string
		for _, module := range modules {
			if module.Supports(system.PlatformKey()) && module.DefaultSelected {
				defaults = append(defaults, module.ID)
			}
		}
		plan, err := planner.Build(system, modules, defaults)
		if err != nil {
			t.Errorf("%s default plan: %v", system.PlatformKey(), err)
			continue
		}
		if len(plan.Items) == 0 {
			t.Errorf("%s default plan is empty", system.PlatformKey())
		}
		for _, module := range modules {
			if !module.Supports(system.PlatformKey()) {
				continue
			}
			if _, err := planner.Build(system, modules, []string{module.ID}); err != nil {
				t.Errorf("%s plan for %s: %v", system.PlatformKey(), module.ID, err)
			}
		}
	}
}
