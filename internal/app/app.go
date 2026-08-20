package app

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

	"github.com/BA2F/OneClickConfiguration/internal/assets"
	"github.com/BA2F/OneClickConfiguration/internal/catalog"
	"github.com/BA2F/OneClickConfiguration/internal/detect"
	"github.com/BA2F/OneClickConfiguration/internal/domain"
	"github.com/BA2F/OneClickConfiguration/internal/planner"
	"github.com/BA2F/OneClickConfiguration/internal/runner"
	"github.com/BA2F/OneClickConfiguration/internal/state"
	"github.com/BA2F/OneClickConfiguration/internal/tui"
)

type options struct {
	dataDir string
	selects string
	list    bool
	plan    bool
	apply   bool
	dryRun  bool
	json    bool
	version bool
}

func Run(ctx context.Context, args []string, version string, stdin io.Reader, stdout, stderr io.Writer) error {
	if len(args) > 0 {
		switch args[0] {
		case "internal":
			return runInternal(args[1:], stdout, stderr)
		case "retry", "resume", "diagnose":
			return runRecovery(ctx, args[0], args[1:], stdin, stdout, stderr)
		case "bundle":
			return runBundle(args[1:], stdout)
		}
	}
	opts, err := parseOptions(args, stderr)
	if err != nil {
		return err
	}
	if opts.version {
		fmt.Fprintf(stdout, "oneclick %s\n", version)
		return nil
	}

	system, err := detect.System()
	if err != nil {
		return fmt.Errorf("detect system: %w", err)
	}
	dataDir, err := catalog.FindDataDir(opts.dataDir)
	if err != nil {
		return fmt.Errorf("locate project data: %w", err)
	}
	modules, err := catalog.Load(dataDir)
	if err != nil {
		return fmt.Errorf("load module catalog: %w", err)
	}
	if opts.list {
		return printModules(stdout, system, modules, opts.json)
	}

	selected, action, err := selectAction(ctx, opts, system, modules, stdin, stdout)
	if err != nil {
		return err
	}
	if action == tui.ActionQuit {
		return nil
	}

	plan, err := planner.Build(system, modules, selected)
	if err != nil {
		return fmt.Errorf("build plan: %w", err)
	}
	if opts.json && action == actionPlanOnly {
		return writeJSON(stdout, plan)
	}
	printPlan(stdout, plan)
	if action == actionPlanOnly {
		return nil
	}

	dryRun := action == tui.ActionDryRun
	return executePlan(ctx, dataDir, system, plan, dryRun, opts.json, nil, stdin, stdout, stderr)
}

func runInternal(args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 || args[0] != "deploy" {
		return errors.New("unknown internal command")
	}
	var request assets.Request
	flags := flag.NewFlagSet("internal deploy", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.StringVar(&request.Source, "source", "", "asset source")
	flags.StringVar(&request.Target, "target", "", "deployment target")
	flags.StringVar(&request.Mode, "mode", "overlay", "deployment mode")
	flags.StringVar(&request.ModuleID, "module", "", "module ID")
	flags.StringVar(&request.TargetHome, "home", "", "target home")
	flags.StringVar(&request.AssetRoot, "asset-root", "", "allowed asset root")
	flags.StringVar(&request.BackupRoot, "backup-root", "", "backup root")
	flags.StringVar(&request.ManifestPath, "manifest", "", "change manifest")
	flags.BoolVar(&request.Tree, "tree", false, "deploy a directory tree")
	if err := flags.Parse(args[1:]); err != nil {
		return err
	}
	changes, err := assets.Deploy(request)
	if err != nil {
		return err
	}
	return writeJSON(stdout, changes)
}

func executePlan(ctx context.Context, dataDir string, system domain.System, plan domain.Plan, dryRun, asJSON bool, recovery any, stdin io.Reader, stdout, stderr io.Writer) error {
	runStore, err := state.New(system, plan.Selected, plan)
	if err != nil {
		return fmt.Errorf("create run state: %w", err)
	}
	if recovery != nil {
		if err := runStore.WriteJSON("recovery.json", recovery); err != nil {
			return fmt.Errorf("record recovery origin: %w", err)
		}
	}
	if plan.NeedsPrivilege() && !dryRun {
		fmt.Fprintln(stdout, "需要管理员权限；密码只交给 sudo 校验，本程序不会读取或保存密码。")
		sudoSession, err := runner.Authenticate(ctx, stdin, stdout, stderr)
		if err != nil {
			return fmt.Errorf("authenticate sudo: %w", err)
		}
		defer sudoSession.Close()
	}

	executor := &runner.Executor{DataDir: dataDir, In: stdin, Out: stdout, Store: runStore}
	runErr := executor.Execute(ctx, plan, dryRun)
	result := runStore.State
	if asJSON {
		_ = writeJSON(stdout, result)
	} else {
		printResult(stdout, result, runStore.RunDir)
	}
	if runErr != nil {
		return fmt.Errorf("configuration completed with errors: %w", runErr)
	}
	return nil
}

func runRecovery(ctx context.Context, command string, args []string, stdin io.Reader, stdout, stderr io.Writer) error {
	dryRun := false
	if len(args) > 0 && args[len(args)-1] == "--dry-run" {
		dryRun = true
		args = args[:len(args)-1]
	}
	if (command == "retry" && len(args) != 2) || (command != "retry" && len(args) != 1) {
		return fmt.Errorf("usage: oneclick %s <run-dir>%s [--dry-run]", command, map[bool]string{true: " <module-id>"}[command == "retry"])
	}
	previous, err := state.LoadRun(args[0])
	if err != nil {
		return err
	}
	system, err := detect.System()
	if err != nil {
		return err
	}
	if system.PlatformKey() != previous.System.PlatformKey() || system.Arch != previous.System.Arch {
		return fmt.Errorf("run belongs to %s/%s, current system is %s/%s", previous.System.PlatformKey(), previous.System.Arch, system.PlatformKey(), system.Arch)
	}
	dataDir, err := catalog.FindDataDir("")
	if err != nil {
		return err
	}
	modules, err := catalog.Load(dataDir)
	if err != nil {
		return err
	}
	var selected []string
	switch command {
	case "retry":
		selected = []string{args[1]}
	case "diagnose":
		selected = []string{"system.diagnostics"}
		dryRun = true
	case "resume":
		for id, module := range previous.State.Modules {
			if module.Status != domain.StatusSuccess &&
				module.Status != domain.StatusSuccessWithWarnings &&
				module.Status != domain.StatusWaitingRelogin &&
				module.Status != domain.StatusWaitingReboot {
				selected = append(selected, id)
			}
		}
		if len(selected) == 0 {
			fmt.Fprintln(stdout, "原运行没有待恢复组件。")
			return nil
		}
	}
	plan, err := planner.Build(system, modules, selected)
	if err != nil {
		return err
	}
	printPlan(stdout, plan)
	recovery := map[string]any{"command": command, "source_run_id": previous.State.RunID, "source_run_dir": previous.Dir}
	return executePlan(ctx, dataDir, system, plan, dryRun, false, recovery, stdin, stdout, stderr)
}

func runBundle(args []string, stdout io.Writer) error {
	if len(args) < 1 || len(args) > 2 {
		return errors.New("usage: oneclick bundle <run-dir> [output.tar.gz]")
	}
	output := ""
	if len(args) == 2 {
		output = args[1]
	}
	path, err := state.ExportBundle(args[0], output)
	if err != nil {
		return fmt.Errorf("export diagnostic bundle: %w", err)
	}
	fmt.Fprintf(stdout, "脱敏诊断包：%s\n", path)
	return nil
}

const actionPlanOnly tui.Action = 3

func parseOptions(args []string, stderr io.Writer) (options, error) {
	var opts options
	flags := flag.NewFlagSet("oneclick", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.StringVar(&opts.dataDir, "data-dir", "", "项目数据目录（包含 modules/ 和 assets/）")
	flags.StringVar(&opts.selects, "select", "", "组件 ID，以逗号分隔；也可使用 default 或 all")
	flags.BoolVar(&opts.list, "list", false, "列出当前平台可用组件")
	flags.BoolVar(&opts.plan, "plan", false, "只生成执行计划，不执行探测或变更")
	flags.BoolVar(&opts.apply, "apply", false, "执行所选组件")
	flags.BoolVar(&opts.dryRun, "dry-run", false, "运行探测阶段，不修改系统")
	flags.BoolVar(&opts.json, "json", false, "输出 JSON")
	flags.BoolVar(&opts.version, "version", false, "显示版本")
	flags.Usage = func() {
		fmt.Fprintln(stderr, "用法: oneclick [--list] [--select default|all|id,...] [--plan|--dry-run|--apply]")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		return opts, err
	}
	if flags.NArg() != 0 {
		return opts, fmt.Errorf("unexpected positional arguments: %s", strings.Join(flags.Args(), " "))
	}
	actions := 0
	for _, enabled := range []bool{opts.plan, opts.apply, opts.dryRun} {
		if enabled {
			actions++
		}
	}
	if actions > 1 {
		return opts, errors.New("--plan, --dry-run and --apply are mutually exclusive")
	}
	if opts.selects != "" && actions == 0 && !opts.list {
		return opts, errors.New("--select requires one of --plan, --dry-run or --apply")
	}
	return opts, nil
}

func selectAction(ctx context.Context, opts options, system domain.System, modules []domain.Module, stdin io.Reader, stdout io.Writer) ([]string, tui.Action, error) {
	if opts.plan || opts.apply || opts.dryRun {
		selected, err := parseSelection(opts.selects, system, modules)
		if err != nil {
			return nil, tui.ActionQuit, err
		}
		switch {
		case opts.plan:
			return selected, actionPlanOnly, nil
		case opts.dryRun:
			return selected, tui.ActionDryRun, nil
		default:
			return selected, tui.ActionApply, nil
		}
	}
	result, err := tui.Select(ctx, system, modules, stdin, stdout)
	if err != nil {
		return nil, tui.ActionQuit, fmt.Errorf("run TUI: %w", err)
	}
	return result.Selected, result.Action, nil
}

func parseSelection(value string, system domain.System, modules []domain.Module) ([]string, error) {
	value = strings.TrimSpace(value)
	if value == "" || value == "default" {
		var selected []string
		for _, module := range modules {
			if module.Supports(system.PlatformKey()) && module.DefaultSelected {
				selected = append(selected, module.ID)
			}
		}
		return selected, nil
	}
	if value == "all" {
		var selected []string
		selectedGroups := make(map[string]bool)
		for _, module := range modules {
			if module.Supports(system.PlatformKey()) {
				if module.SelectionGroup != "" {
					if selectedGroups[module.SelectionGroup] || !module.DefaultSelected {
						continue
					}
					selectedGroups[module.SelectionGroup] = true
				}
				selected = append(selected, module.ID)
			}
		}
		return selected, nil
	}
	seen := make(map[string]bool)
	var selected []string
	for _, id := range strings.Split(value, ",") {
		id = strings.TrimSpace(id)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		selected = append(selected, id)
	}
	if len(selected) == 0 {
		return nil, errors.New("selection is empty")
	}
	return selected, nil
}

func printModules(out io.Writer, system domain.System, modules []domain.Module, asJSON bool) error {
	available := make([]domain.Module, 0, len(modules))
	for _, module := range modules {
		if module.Supports(system.PlatformKey()) {
			available = append(available, module)
		}
	}
	if asJSON {
		return writeJSON(out, available)
	}
	fmt.Fprintf(out, "平台: %s (%s)\n", system.PlatformKey(), system.Arch)
	for _, module := range available {
		marker := " "
		if module.DefaultSelected {
			marker = "*"
		}
		experimental := ""
		if module.Experimental(system.PlatformKey()) {
			experimental = " [实验性]"
		}
		fmt.Fprintf(out, "%s %-28s %s%s\n", marker, module.ID, module.Name, experimental)
	}
	return nil
}

func printPlan(out io.Writer, plan domain.Plan) {
	fmt.Fprintln(out, "\n执行计划")
	for index, item := range plan.Items {
		privilege := ""
		if item.Module.Privilege == "system" || item.Module.Privilege == "mixed" {
			privilege = " · sudo"
		}
		fmt.Fprintf(out, "%2d. %-28s %s%s\n", index+1, item.Module.ID, item.Module.Name, privilege)
	}
	for _, warning := range plan.Warnings {
		fmt.Fprintf(out, "警告: %s\n", warning)
	}
}

func printResult(out io.Writer, result domain.RunState, runDir string) {
	counts := make(map[domain.Status]int)
	for _, module := range result.Modules {
		counts[module.Status]++
	}
	statuses := make([]string, 0, len(counts))
	for status, count := range counts {
		statuses = append(statuses, fmt.Sprintf("%s=%d", status, count))
	}
	sort.Strings(statuses)
	fmt.Fprintf(out, "\n运行结束：%s\n", strings.Join(statuses, ", "))
	if counts[domain.StatusWaitingRelogin] > 0 {
		fmt.Fprintln(out, "下一步：请注销并重新登录，使桌面会话、输入法或用户服务配置生效。")
	}
	if counts[domain.StatusWaitingReboot] > 0 {
		fmt.Fprintln(out, "下一步：运行状态已保存，请在方便时重启系统。")
	}
	fmt.Fprintf(out, "现场记录：%s\n", runDir)
}

func writeJSON(out io.Writer, value any) error {
	encoder := json.NewEncoder(out)
	encoder.SetIndent("", "  ")
	return encoder.Encode(value)
}

func IsTerminal(file *os.File) bool {
	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}
