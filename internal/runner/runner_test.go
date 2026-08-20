package runner

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/BA2F/OneClickConfiguration/internal/domain"
	"github.com/BA2F/OneClickConfiguration/internal/state"
)

func TestRecoverableFailureDoesNotStopIndependentModule(t *testing.T) {
	plan, store := testPlan(t, "recoverable")
	var output bytes.Buffer
	err := (&Executor{DataDir: t.TempDir(), Out: &output, Store: store}).Execute(context.Background(), plan, false)
	var runErr RunError
	if !errors.As(err, &runErr) || len(runErr.Failed) != 1 || runErr.Failed[0] != "first" {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := store.State.Modules["first"]; got.Status != domain.StatusFailedRecoverable || got.ExitCode != 23 {
		t.Fatalf("unexpected first state: %#v", got)
	}
	if got := store.State.Modules["second"]; got.Status != domain.StatusSuccess {
		t.Fatalf("independent module did not continue: %#v", got)
	}
	if _, err := os.Stat(filepath.Join(store.RunDir, "errors", "first.json")); err != nil {
		t.Fatalf("missing error record: %v", err)
	}
	if _, err := os.Stat(filepath.Join(store.RunDir, "agent-context.md")); err != nil {
		t.Fatalf("missing agent context: %v", err)
	}
}

func TestFatalFailureStopsRemainingModules(t *testing.T) {
	plan, store := testPlan(t, "fatal")
	err := (&Executor{DataDir: t.TempDir(), Out: &bytes.Buffer{}, Store: store}).Execute(context.Background(), plan, false)
	if err == nil {
		t.Fatal("expected run error")
	}
	if got := store.State.Modules["first"].Status; got != domain.StatusFailedFatal {
		t.Fatalf("got %s", got)
	}
	if got := store.State.Modules["second"].Status; got != domain.StatusBlockedDependency {
		t.Fatalf("got %s", got)
	}
}

func TestStructuredResultRequestsRelogin(t *testing.T) {
	t.Setenv("OCC_STATE_DIR", t.TempDir())
	scriptDir := t.TempDir()
	script := filepath.Join(scriptDir, "result.sh")
	content := `#!/bin/sh
printf '%s\n' '{"status":"success","changed":false,"summary":"input method installed","needs_relogin":true}' > "$OCC_RESULT_FILE"
`
	if err := os.WriteFile(script, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	system := domain.System{OS: "darwin", Distro: "macos", Arch: "arm64", TargetUser: "tester", TargetHome: t.TempDir()}
	module := domain.Module{ID: "input", Name: "Input", Dir: scriptDir, TimeoutSeconds: 2}
	plan := domain.Plan{CreatedAt: time.Now(), System: system, Selected: []string{"input"}, Items: []domain.PlanItem{{Module: module, Adapter: script}}}
	store, err := state.New(system, plan.Selected, plan)
	if err != nil {
		t.Fatal(err)
	}
	if err := (&Executor{DataDir: t.TempDir(), Out: &bytes.Buffer{}, Store: store}).Execute(context.Background(), plan, false); err != nil {
		t.Fatal(err)
	}
	got := store.State.Modules["input"]
	if got.Status != domain.StatusWaitingRelogin || got.Changed || got.Summary != "input method installed" {
		t.Fatalf("unexpected state: %#v", got)
	}
}

func testPlan(t *testing.T, policy string) (domain.Plan, *state.Store) {
	t.Helper()
	t.Setenv("OCC_STATE_DIR", t.TempDir())
	scriptDir := t.TempDir()
	failing := filepath.Join(scriptDir, "fail.sh")
	success := filepath.Join(scriptDir, "success.sh")
	if err := os.WriteFile(failing, []byte("#!/bin/sh\n[ \"$1\" = probe ] && exit 23\nexit 0\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(success, []byte("#!/bin/sh\nexit 0\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	system := domain.System{OS: "darwin", Distro: "macos", Arch: "arm64", TargetUser: "tester", TargetHome: t.TempDir()}
	first := domain.Module{ID: "first", Name: "First", FailurePolicy: policy, Dir: scriptDir, TimeoutSeconds: 2}
	second := domain.Module{ID: "second", Name: "Second", Dir: scriptDir, TimeoutSeconds: 2}
	plan := domain.Plan{CreatedAt: time.Now(), System: system, Selected: []string{"first", "second"}, Items: []domain.PlanItem{{Module: first, Adapter: failing}, {Module: second, Adapter: success}}}
	store, err := state.New(system, plan.Selected, plan)
	if err != nil {
		t.Fatal(err)
	}
	return plan, store
}
