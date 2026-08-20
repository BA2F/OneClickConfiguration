package assets

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOverlayBacksUpAndRecordsChange(t *testing.T) {
	assetRoot := t.TempDir()
	home := t.TempDir()
	backup := t.TempDir()
	manifest := filepath.Join(t.TempDir(), "manifest.json")
	source := filepath.Join(assetRoot, "config")
	target := filepath.Join(home, ".config", "app", "config")
	write(t, source, "new\n")
	write(t, target, "old\n")

	changes, err := Deploy(Request{
		Source: source, Target: target, Mode: "overlay", ModuleID: "test.module",
		TargetHome: home, AssetRoot: assetRoot, BackupRoot: backup, ManifestPath: manifest,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(changes) != 1 || changes[0].Action != "updated" || changes[0].Backup == "" {
		t.Fatalf("unexpected change: %#v", changes)
	}
	if got := read(t, target); got != "new\n" {
		t.Fatalf("target=%q", got)
	}
	if got := read(t, changes[0].Backup); got != "old\n" {
		t.Fatalf("backup=%q", got)
	}
	var recorded []Change
	if err := json.Unmarshal([]byte(read(t, manifest)), &recorded); err != nil || len(recorded) != 1 {
		t.Fatalf("manifest=%#v err=%v", recorded, err)
	}
}

func TestManagedBlockPreservesUserContentAndIsIdempotent(t *testing.T) {
	assetRoot := t.TempDir()
	home := t.TempDir()
	source := filepath.Join(assetRoot, "block")
	target := filepath.Join(home, ".zshrc")
	write(t, source, "source managed.zsh\n")
	write(t, target, "export USER_SETTING=1\n")
	request := Request{Source: source, Target: target, Mode: "managed-block", ModuleID: "terminal", TargetHome: home, AssetRoot: assetRoot, BackupRoot: t.TempDir()}
	if _, err := Deploy(request); err != nil {
		t.Fatal(err)
	}
	first := read(t, target)
	if !strings.Contains(first, "export USER_SETTING=1") || strings.Count(first, "OneClickConfiguration:terminal") != 2 {
		t.Fatalf("unexpected managed file: %q", first)
	}
	changes, err := Deploy(request)
	if err != nil {
		t.Fatal(err)
	}
	if changes[0].Action != "unchanged" || read(t, target) != first {
		t.Fatalf("deployment is not idempotent: %#v", changes[0])
	}
}

func TestRejectsTargetOutsideHome(t *testing.T) {
	assetRoot := t.TempDir()
	source := filepath.Join(assetRoot, "config")
	write(t, source, "data")
	_, err := Deploy(Request{Source: source, Target: filepath.Join(t.TempDir(), "outside"), Mode: "overlay", ModuleID: "test", TargetHome: t.TempDir(), AssetRoot: assetRoot})
	if err == nil || !strings.Contains(err.Error(), "outside") {
		t.Fatalf("expected outside-home error, got %v", err)
	}
}

func TestRejectsSymlinkEscape(t *testing.T) {
	assetRoot := t.TempDir()
	home := t.TempDir()
	outside := t.TempDir()
	source := filepath.Join(assetRoot, "config")
	write(t, source, "data")
	if err := os.Symlink(outside, filepath.Join(home, ".config")); err != nil {
		t.Fatal(err)
	}
	_, err := Deploy(Request{Source: source, Target: filepath.Join(home, ".config", "escaped"), Mode: "overlay", ModuleID: "test", TargetHome: home, AssetRoot: assetRoot})
	if err == nil || !strings.Contains(err.Error(), "outside") {
		t.Fatalf("expected symlink escape error, got %v", err)
	}
}

func write(t *testing.T, path, value string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(value), 0o600); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}
