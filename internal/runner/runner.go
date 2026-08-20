package runner

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/BA2F/OneClickConfiguration/internal/domain"
	"github.com/BA2F/OneClickConfiguration/internal/state"
)

type Executor struct {
	DataDir string
	In      io.Reader
	Out     io.Writer
	Store   *state.Store
}

type RunError struct {
	Failed []string
}

type AdapterError struct {
	Code    int
	Message string
}

func (e AdapterError) Error() string { return e.Message }

func (e RunError) Error() string {
	return "failed modules: " + strings.Join(e.Failed, ", ")
}

func (e *Executor) Execute(ctx context.Context, plan domain.Plan, dryRun bool) error {
	failed := map[string]bool{}
	failedIDs := make([]string, 0)
	fatalFailure := false
	finalizers := make([]domain.PlanItem, 0)
	providers := map[string]string{}
	for _, item := range plan.Items {
		for _, capability := range item.Module.Provides {
			providers[capability] = item.Module.ID
		}
	}

	for _, item := range plan.Items {
		if fatalFailure {
			moduleState := domain.ModuleState{ID: item.Module.ID, Status: domain.StatusBlockedDependency, Summary: "not run after a fatal module failure"}
			if err := e.Store.SetModule(moduleState); err != nil {
				return err
			}
			fmt.Fprintf(e.Out, "[blocked] %s (fatal failure)\n", item.Module.Name)
			continue
		}
		if blockedBy(item.Module, failed, providers) {
			moduleState := domain.ModuleState{ID: item.Module.ID, Status: domain.StatusBlockedDependency, Summary: "dependency failed"}
			if err := e.Store.SetModule(moduleState); err != nil {
				return err
			}
			fmt.Fprintf(e.Out, "[blocked] %s\n", item.Module.Name)
			continue
		}

		started := time.Now()
		logPath := e.Store.LogPath(item.Module.ID)
		moduleState := domain.ModuleState{ID: item.Module.ID, Status: domain.StatusRunning, Phase: "probe", LogPath: logPath, StartedAt: started}
		if err := e.Store.SetModule(moduleState); err != nil {
			return err
		}
		fmt.Fprintf(e.Out, "\n==> %s\n", item.Module.Name)

		phases := []string{"probe"}
		if !dryRun {
			phases = append(phases, "apply", "verify")
		}
		var phaseErr error
		for _, phase := range phases {
			moduleState.Phase = phase
			_ = e.Store.SetModule(moduleState)
			fmt.Fprintf(e.Out, "  - %s\n", phase)
			phaseResult, err := e.runPhase(ctx, plan.System, item, phase, logPath, "")
			if err != nil {
				phaseErr = fmt.Errorf("%s: %w", phase, err)
				break
			}
			if phaseResult.Changed != nil {
				moduleState.Changed = moduleState.Changed || *phaseResult.Changed
			} else if phase == "apply" {
				moduleState.Changed = true
			}
			if phaseResult.Summary != "" {
				moduleState.Summary = phaseResult.Summary
			}
			moduleState.Warnings = append(moduleState.Warnings, phaseResult.Warnings...)
			moduleState.NeedsRelogin = moduleState.NeedsRelogin || phaseResult.NeedsRelogin
			moduleState.NeedsReboot = moduleState.NeedsReboot || phaseResult.NeedsReboot
		}

		moduleState.EndedAt = time.Now()
		moduleState.DurationMillis = moduleState.EndedAt.Sub(started).Milliseconds()
		if phaseErr != nil {
			moduleState.Error = phaseErr.Error()
			moduleState.Summary = "module failed; inspect log and retry this module"
			var adapterErr AdapterError
			if errors.As(phaseErr, &adapterErr) {
				moduleState.ExitCode = adapterErr.Code
			}
			if item.Module.FailurePolicy == "fatal" {
				moduleState.Status = domain.StatusFailedFatal
				moduleState.Summary = "fatal module failure; remaining modifications stopped"
				fatalFailure = true
			} else {
				moduleState.Status = domain.StatusFailedRecoverable
			}
			failed[item.Module.ID] = true
			failedIDs = append(failedIDs, item.Module.ID)
			fmt.Fprintf(e.Out, "  [failed] %v\n", phaseErr)
		} else if dryRun {
			moduleState.Status = domain.StatusSuccess
			moduleState.Summary = "probe succeeded; no changes made"
			fmt.Fprintln(e.Out, "  [ok] dry-run probe completed")
		} else {
			switch {
			case moduleState.NeedsReboot:
				moduleState.Status = domain.StatusWaitingReboot
				fmt.Fprintln(e.Out, "  [ok] verified; reboot required")
			case moduleState.NeedsRelogin:
				moduleState.Status = domain.StatusWaitingRelogin
				fmt.Fprintln(e.Out, "  [ok] verified; log out and back in")
			case len(moduleState.Warnings) > 0:
				moduleState.Status = domain.StatusSuccessWithWarnings
				fmt.Fprintln(e.Out, "  [ok] verified with warnings")
			default:
				moduleState.Status = domain.StatusSuccess
				fmt.Fprintln(e.Out, "  [ok] verified")
			}
			if moduleState.Summary == "" {
				moduleState.Summary = "apply and verification succeeded"
			}
		}
		if err := e.Store.SetModule(moduleState); err != nil {
			return err
		}
		if phaseErr == nil && !dryRun && item.Module.Finalize {
			finalizers = append(finalizers, item)
		}
		if phaseErr != nil {
			if err := e.Store.WriteError(moduleState); err != nil {
				return err
			}
		}
	}

	for index := len(finalizers) - 1; index >= 0; index-- {
		item := finalizers[index]
		moduleState := e.Store.State.Modules[item.Module.ID]
		moduleState.Phase = "finalize"
		fmt.Fprintf(e.Out, "\n==> %s (finalize)\n", item.Module.Name)
		outcome := "success"
		if len(failedIDs) > 0 {
			outcome = "partial"
		}
		phaseResult, err := e.runPhase(ctx, plan.System, item, "finalize", moduleState.LogPath, outcome)
		if err != nil {
			moduleState.Error = "finalize: " + err.Error()
			moduleState.Summary = "finalizer failed; pre-change state remains recorded"
			moduleState.EndedAt = time.Now()
			moduleState.DurationMillis = moduleState.EndedAt.Sub(moduleState.StartedAt).Milliseconds()
			var adapterErr AdapterError
			if errors.As(err, &adapterErr) {
				moduleState.ExitCode = adapterErr.Code
			}
			if item.Module.FailurePolicy == "fatal" {
				moduleState.Status = domain.StatusFailedFatal
			} else {
				moduleState.Status = domain.StatusFailedRecoverable
			}
			failedIDs = append(failedIDs, item.Module.ID)
			fmt.Fprintf(e.Out, "  [failed] finalize: %v\n", err)
			_ = e.Store.WriteError(moduleState)
		} else {
			if phaseResult.Changed != nil {
				moduleState.Changed = moduleState.Changed || *phaseResult.Changed
			}
			if phaseResult.Summary != "" {
				moduleState.Summary = phaseResult.Summary
			}
			moduleState.Warnings = append(moduleState.Warnings, phaseResult.Warnings...)
			moduleState.NeedsRelogin = moduleState.NeedsRelogin || phaseResult.NeedsRelogin
			moduleState.NeedsReboot = moduleState.NeedsReboot || phaseResult.NeedsReboot
			moduleState.EndedAt = time.Now()
			moduleState.DurationMillis = moduleState.EndedAt.Sub(moduleState.StartedAt).Milliseconds()
			moduleState.Status = resultStatus(moduleState)
			fmt.Fprintln(e.Out, "  [ok] finalizer completed")
		}
		if err := e.Store.SetModule(moduleState); err != nil {
			return err
		}
	}
	if err := e.Store.Complete(); err != nil {
		return err
	}
	if len(failedIDs) > 0 {
		sort.Strings(failedIDs)
		return RunError{Failed: failedIDs}
	}
	return nil
}

func (e *Executor) runPhase(parent context.Context, system domain.System, item domain.PlanItem, phase, logPath, outcome string) (domain.PhaseResult, error) {
	timeout := item.Module.TimeoutSeconds
	if timeout <= 0 {
		timeout = 1800
	}
	ctx, cancel := context.WithTimeout(parent, time.Duration(timeout)*time.Second)
	defer cancel()

	logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return domain.PhaseResult{}, err
	}
	defer logFile.Close()
	var writer io.Writer = logFile
	if item.Module.Interactive {
		writer = io.MultiWriter(logFile, e.Out)
	}
	fmt.Fprintf(writer, "\n[%s] phase=%s adapter=%s\n", time.Now().Format(time.RFC3339), phase, item.Adapter)

	command := exec.CommandContext(ctx, "/bin/sh", item.Adapter, phase)
	command.Dir = item.Module.Dir
	command.Stdout = writer
	command.Stderr = writer
	if item.Module.Interactive {
		command.Stdin = e.In
	}
	executable, _ := os.Executable()
	resultPath := filepath.Join(e.Store.RunDir, "results", item.Module.ID+"."+phase+".json")
	_ = os.Remove(resultPath)
	command.Env = append(os.Environ(),
		"OCC_MODULE_ID="+item.Module.ID,
		"OCC_PLATFORM="+system.PlatformKey(),
		"OCC_OS="+system.OS,
		"OCC_DISTRO="+system.Distro,
		"OCC_VERSION="+system.Version,
		"OCC_CODENAME="+system.Codename,
		"OCC_ARCH="+system.Arch,
		"OCC_TIMEZONE="+system.Timezone,
		"OCC_DESKTOP="+system.Desktop,
		"OCC_SESSION_TYPE="+system.Session,
		"OCC_FILESYSTEM="+system.Filesystem,
		"OCC_TARGET_USER="+system.TargetUser,
		"OCC_TARGET_HOME="+system.TargetHome,
		"OCC_DATA_DIR="+e.DataDir,
		"OCC_ASSET_DIR="+filepath.Join(e.DataDir, "assets"),
		"OCC_EXECUTABLE="+executable,
		"OCC_RUN_DIR="+e.Store.RunDir,
		"OCC_BACKUP_DIR="+filepath.Join(e.Store.RunDir, "backups"),
		"OCC_CHANGE_MANIFEST="+filepath.Join(e.Store.RunDir, "changes", "manifest.json"),
		"OCC_RESULT_FILE="+resultPath,
		"OCC_RUN_OUTCOME="+outcome,
	)
	if err := command.Run(); err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return domain.PhaseResult{}, AdapterError{Code: 124, Message: fmt.Sprintf("timed out after %ds", timeout)}
		}
		if exit, ok := err.(*exec.ExitError); ok {
			return domain.PhaseResult{}, AdapterError{Code: exit.ExitCode(), Message: fmt.Sprintf("adapter exited with code %d", exit.ExitCode())}
		}
		return domain.PhaseResult{}, err
	}
	content, err := os.ReadFile(resultPath)
	if os.IsNotExist(err) {
		return domain.PhaseResult{}, nil
	}
	if err != nil {
		return domain.PhaseResult{}, err
	}
	var result domain.PhaseResult
	if err := json.Unmarshal(content, &result); err != nil {
		return domain.PhaseResult{}, fmt.Errorf("decode adapter result: %w", err)
	}
	if result.Status == domain.StatusFailedRecoverable || result.Status == domain.StatusFailedFatal {
		return result, AdapterError{Code: 1, Message: "adapter reported " + string(result.Status)}
	}
	return result, nil
}

func resultStatus(moduleState domain.ModuleState) domain.Status {
	switch {
	case moduleState.NeedsReboot:
		return domain.StatusWaitingReboot
	case moduleState.NeedsRelogin:
		return domain.StatusWaitingRelogin
	case len(moduleState.Warnings) > 0:
		return domain.StatusSuccessWithWarnings
	default:
		return domain.StatusSuccess
	}
}

func blockedBy(module domain.Module, failed map[string]bool, providers map[string]string) bool {
	for _, requirement := range module.Requires {
		if failed[requirement] {
			return true
		}
		if provider := providers[requirement]; provider != "" && failed[provider] {
			return true
		}
	}
	return false
}

func SelectionCSV(values []string) string {
	return strings.Join(values, ",")
}
