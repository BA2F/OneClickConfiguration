package runner

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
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

func (e *Executor) Execute(ctx context.Context, plan domain.Plan, dryRun bool) error {
	failed := map[string]bool{}
	providers := map[string]string{}
	for _, item := range plan.Items {
		for _, capability := range item.Module.Provides {
			providers[capability] = item.Module.ID
		}
	}

	for _, item := range plan.Items {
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
		if phaseErr != nil {
			moduleState.Error = phaseErr.Error()
			moduleState.Summary = "module failed; inspect log and retry this module"
			moduleState.Status = domain.StatusFailedRecoverable
			failed[item.Module.ID] = true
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
	}
	return e.Store.Complete()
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
	command.Env = append(os.Environ(),
		"OCC_MODULE_ID="+item.Module.ID,
		"OCC_PLATFORM="+system.PlatformKey(),
		"OCC_OS="+system.OS,
		"OCC_DISTRO="+system.Distro,
		"OCC_TARGET_USER="+system.TargetUser,
		"OCC_TARGET_HOME="+system.TargetHome,
		"OCC_DATA_DIR="+e.DataDir,
		"OCC_ASSET_DIR="+filepath.Join(e.DataDir, "assets"),
	)
	if err := command.Run(); err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return fmt.Errorf("timed out after %ds", timeout)
		}
		if exit, ok := err.(*exec.ExitError); ok {
			return fmt.Errorf("adapter exited with code %d", exit.ExitCode())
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
