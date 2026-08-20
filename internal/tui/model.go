package tui

import (
	"context"
	"fmt"
	"io"
	"sort"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/BA2F/OneClickConfiguration/internal/domain"
	"github.com/BA2F/OneClickConfiguration/internal/planner"
)

type Action int

const (
	ActionQuit Action = iota
	ActionDryRun
	ActionApply
)

type Result struct {
	Action   Action
	Selected []string
	Plan     domain.Plan
}

type screen int

const (
	screenSelect screen = iota
	screenPlan
)

type Model struct {
	system   domain.System
	modules  []domain.Module
	cursor   int
	selected map[string]bool
	screen   screen
	plan     domain.Plan
	planErr  error
	result   Result
	width    int
	height   int
}

func Select(ctx context.Context, system domain.System, modules []domain.Module, input io.Reader, output io.Writer) (Result, error) {
	selected := map[string]bool{}
	platform := system.PlatformKey()
	for _, module := range modules {
		if module.DefaultSelected && module.Supports(platform) {
			selected[module.ID] = true
		}
	}
	initial := Model{system: system, modules: modules, selected: selected, width: 100, height: 30}
	program := tea.NewProgram(initial, tea.WithContext(ctx), tea.WithInput(input), tea.WithOutput(output))
	final, err := program.Run()
	if err != nil {
		return Result{}, err
	}
	model, ok := final.(Model)
	if !ok {
		return Result{}, fmt.Errorf("unexpected TUI model %T", final)
	}
	return model.result, nil
}

func (m Model) Init() tea.Cmd { return nil }

func (m Model) Update(message tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := message.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	case tea.KeyPressMsg:
		key := msg.String()
		if m.screen == screenSelect {
			switch key {
			case "q", "ctrl+c", "esc":
				m.result = Result{Action: ActionQuit}
				return m, tea.Quit
			case "up", "k":
				if m.cursor > 0 {
					m.cursor--
				}
			case "down", "j":
				if m.cursor < len(m.modules)-1 {
					m.cursor++
				}
			case " ":
				module := m.modules[m.cursor]
				if module.Supports(m.system.PlatformKey()) {
					m.toggle(module)
				}
			case "a":
				selectedGroups := map[string]bool{}
				for _, module := range m.modules {
					if module.Supports(m.system.PlatformKey()) {
						if module.SelectionGroup != "" {
							if selectedGroups[module.SelectionGroup] || !module.DefaultSelected {
								continue
							}
							selectedGroups[module.SelectionGroup] = true
						}
						m.selected[module.ID] = true
					}
				}
			case "n":
				m.selected = map[string]bool{}
			case "enter":
				selection := m.selection()
				m.plan, m.planErr = planner.Build(m.system, m.modules, selection)
				m.screen = screenPlan
			}
		} else {
			switch key {
			case "q", "ctrl+c":
				m.result = Result{Action: ActionQuit}
				return m, tea.Quit
			case "b", "esc":
				m.screen = screenSelect
			case "d":
				if m.planErr == nil {
					m.result = Result{Action: ActionDryRun, Selected: m.selection(), Plan: m.plan}
					return m, tea.Quit
				}
			case "e", "enter":
				if m.planErr == nil {
					m.result = Result{Action: ActionApply, Selected: m.selection(), Plan: m.plan}
					return m, tea.Quit
				}
			}
		}
	}
	return m, nil
}

func (m Model) View() tea.View {
	if m.screen == screenPlan {
		return tea.NewView(m.planView())
	}
	return tea.NewView(m.selectView())
}

func (m Model) selectView() string {
	var b strings.Builder
	b.WriteString(title("OneClickConfiguration"))
	b.WriteString("\n")
	b.WriteString(dim(fmt.Sprintf("%s %s · %s · %s · %s\n", m.system.PlatformKey(), m.system.Version, m.system.Arch, m.system.Filesystem, m.system.Timezone)))
	b.WriteString(dim(fmt.Sprintf("目标用户: %s · 会话: %s/%s\n\n", m.system.TargetUser, m.system.Desktop, m.system.Session)))

	lastCategory := ""
	for index, module := range m.modules {
		if module.Category != lastCategory {
			if lastCategory != "" {
				b.WriteString("\n")
			}
			b.WriteString(accent("  " + module.Category + "\n"))
			lastCategory = module.Category
		}
		pointer := "  "
		if index == m.cursor {
			pointer = cyan("› ")
		}
		supported := module.Supports(m.system.PlatformKey())
		mark := "[ ]"
		if m.selected[module.ID] {
			mark = green("[✓]")
		}
		if module.SelectionGroup != "" {
			mark = "( )"
			if m.selected[module.ID] {
				mark = green("(●)")
			}
		}
		line := fmt.Sprintf("%s%s %s", pointer, mark, module.Name)
		if !supported {
			line = dim(fmt.Sprintf("%s[-] %s (此平台不支持)", pointer, module.Name))
		} else if module.Experimental(m.system.PlatformKey()) {
			line += yellow("  实验性")
		}
		b.WriteString(line + "\n")
		if index == m.cursor {
			b.WriteString(dim("      " + module.Description + "\n"))
		}
	}
	b.WriteString("\n")
	b.WriteString(dim("↑/↓ 或 j/k 移动 · Space 选择 · a 全选 · n 清空 · Enter 查看计划 · q 退出\n"))
	return b.String()
}

func (m *Model) toggle(module domain.Module) {
	wasSelected := m.selected[module.ID]
	if module.SelectionGroup != "" && !wasSelected {
		for _, candidate := range m.modules {
			if candidate.SelectionGroup == module.SelectionGroup {
				delete(m.selected, candidate.ID)
			}
		}
	}
	m.selected[module.ID] = !wasSelected
}

func (m Model) planView() string {
	var b strings.Builder
	b.WriteString(title("执行计划"))
	b.WriteString("\n\n")
	if m.planErr != nil {
		b.WriteString(red("无法生成计划: " + m.planErr.Error() + "\n\n"))
		b.WriteString(dim("b 返回修改 · q 退出\n"))
		return b.String()
	}
	for index, item := range m.plan.Items {
		line := fmt.Sprintf("%2d. %s", index+1, item.Module.Name)
		if item.Experimental {
			line += yellow("  [实验性]")
		}
		line += dim(fmt.Sprintf("  风险:%s 权限:%s", item.Module.Risk, item.Module.Privilege))
		b.WriteString(line + "\n")
	}
	if len(m.plan.Warnings) > 0 {
		b.WriteString("\n" + yellow("警告\n"))
		for _, warning := range m.plan.Warnings {
			b.WriteString(yellow("  • "+warning) + "\n")
		}
	}
	b.WriteString("\n")
	if m.plan.NeedsPrivilege() {
		b.WriteString(dim("执行时会调用系统 sudo 提示一次认证；密码不会被本项目读取或保存。\n"))
	}
	b.WriteString(dim("e/Enter 执行 · d 只读检查 · b 返回 · q 退出\n"))
	return b.String()
}

func (m Model) selection() []string {
	result := make([]string, 0, len(m.selected))
	for id, selected := range m.selected {
		if selected {
			result = append(result, id)
		}
	}
	sort.Strings(result)
	return result
}

const reset = "\x1b[0m"

func title(value string) string  { return "\x1b[1;38;5;45m" + value + reset }
func accent(value string) string { return "\x1b[1;38;5;75m" + value + reset }
func cyan(value string) string   { return "\x1b[38;5;45m" + value + reset }
func green(value string) string  { return "\x1b[38;5;82m" + value + reset }
func yellow(value string) string { return "\x1b[38;5;220m" + value + reset }
func red(value string) string    { return "\x1b[38;5;203m" + value + reset }
func dim(value string) string    { return "\x1b[2m" + value + reset }
