package runner

import (
	"context"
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
			if err := e.runPhase(ctx, plan.System, item, phase, logPath); err != nil {
				phaseErr = fmt.Errorf("%s: %w", phase, err)
				break
			}
			if phase == "apply" {
				moduleState.Changed = true
			}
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
			moduleState.Status = domain.StatusSuccess
			moduleState.Summary = "apply and verification succeeded"
			fmt.Fprintln(e.Out, "  [ok] verified")
		}
		if err := e.Store.SetModule(moduleState); err != nil {
			return err
		}
		if phaseErr != nil {
			if err := e.Store.WriteError(moduleState); err != nil {
				return err
			}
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

func (e *Executor) runPhase(parent context.Context, system domain.System, item domain.PlanItem, phase, logPath string) error {
	timeout := item.Module.TimeoutSeconds
	if timeout <= 0 {
		timeout = 1800
	}
	ctx, cancel := context.WithTimeout(parent, time.Duration(timeout)*time.Second)
	defer cancel()

	logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	defer logFile.Close()
	writer := io.MultiWriter(logFile)
	fmt.Fprintf(writer, "\n[%s] phase=%s adapter=%s\n", time.Now().Format(time.RFC3339), phase, item.Adapter)

	command := exec.CommandContext(ctx, "/bin/sh", item.Adapter, phase)
	command.Dir = item.Module.Dir
	command.Stdout = writer
	command.Stderr = writer
	executable, _ := os.Executable()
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
	)
	if err := command.Run(); err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return AdapterError{Code: 124, Message: fmt.Sprintf("timed out after %ds", timeout)}
		}
		if exit, ok := err.(*exec.ExitError); ok {
			return AdapterError{Code: exit.ExitCode(), Message: fmt.Sprintf("adapter exited with code %d", exit.ExitCode())}
		}
		return err
	}
	return nil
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
