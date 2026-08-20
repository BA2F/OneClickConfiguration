package catalog

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/BA2F/OneClickConfiguration/internal/domain"
)

func TestLoadCatalog(t *testing.T) {
	dataDir := t.TempDir()
	moduleDir := filepath.Join(dataDir, "modules", "test")
	if err := os.MkdirAll(filepath.Join(moduleDir, "adapters"), 0o700); err != nil {
		t.Fatal(err)
	}
	manifest := `{
  "schema": 1,
  "id": "test.module",
  "name": "Test",
  "description": "test module",
  "category": "test",
  "risk": "low",
  "privilege": "none",
  "platforms": ["macos"],
  "adapters": {"macos": "adapters/macos.sh"}
}`
	if err := os.WriteFile(filepath.Join(moduleDir, "module.json"), []byte(manifest), 0o600); err != nil {
		t.Fatal(err)
	}
	modules, err := Load(dataDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(modules) != 1 || modules[0].ID != "test.module" || modules[0].Dir != moduleDir {
		t.Fatalf("unexpected catalog: %#v", modules)
	}
}

func TestRejectInvalidFailurePolicy(t *testing.T) {
	module := minimalModule()
	module.FailurePolicy = "ignore"
	if err := validate(module); err == nil {
		t.Fatal("expected validation error")
	}
}

func minimalModule() domain.Module {
	return domain.Module{
		Schema: 1, ID: "test", Name: "Test", Category: "test",
		Platforms: []string{"linux"}, Adapters: map[string]string{"linux": "test.sh"},
	}
}
