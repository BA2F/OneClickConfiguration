package state

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/BA2F/OneClickConfiguration/internal/domain"
)

var secretPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)(authorization\s*[:=]\s*(?:bearer\s+)?)[^\s]+`),
	regexp.MustCompile(`(?i)((?:api[_-]?key|access[_-]?token|password|passwd|proxy_password)\s*[:=]\s*)[^\s]+`),
	regexp.MustCompile(`(?i)(https?://[^\s:/]+:)[^@\s]+@`),
}

func (s *Store) WriteReports() error {
	states := orderedStates(s.State.Modules)
	counts := map[domain.Status]int{}
	for _, module := range states {
		counts[module.Status]++
	}

	var summary strings.Builder
	summary.WriteString("# OneClickConfiguration 运行摘要\n\n")
	fmt.Fprintf(&summary, "- 运行 ID：`%s`\n", s.State.RunID)
	fmt.Fprintf(&summary, "- 平台：`%s/%s`\n", s.System.PlatformKey(), s.System.Arch)
	fmt.Fprintf(&summary, "- 目标用户：`%s`\n", s.System.TargetUser)
	fmt.Fprintf(&summary, "- 完成状态：`%t`\n\n", s.State.Completed)
	summary.WriteString("## 组件结果\n\n")
	summary.WriteString("| 组件 | 状态 | 阶段 | 耗时 | 说明 |\n|---|---|---|---:|---|\n")
	for _, module := range states {
		fmt.Fprintf(&summary, "| `%s` | `%s` | `%s` | %.1fs | %s |\n", module.ID, module.Status, module.Phase, float64(module.DurationMillis)/1000, markdownCell(module.Summary))
	}
	summary.WriteString("\n## 恢复入口\n\n")
	fmt.Fprintf(&summary, "- 重试失败组件：`oneclick retry %q <module-id>`\n", s.RunDir)
	fmt.Fprintf(&summary, "- 继续未完成计划：`oneclick resume %q`\n", s.RunDir)
	fmt.Fprintf(&summary, "- 生成脱敏诊断包：`oneclick bundle %q`\n", s.RunDir)

	if err := atomicWrite(filepath.Join(s.RunDir, "summary.md"), []byte(summary.String()), 0o600); err != nil {
		return err
	}

	var agent strings.Builder
	agent.WriteString("# AI Agent 诊断上下文\n\n")
	agent.WriteString("此文件由程序在本地生成。未经用户明确授权，不应执行提权、回滚或外部上传。\n\n")
	agent.WriteString("## 系统\n\n")
	fmt.Fprintf(&agent, "- 平台：%s %s (%s)\n", s.System.PlatformKey(), s.System.Version, s.System.Arch)
	fmt.Fprintf(&agent, "- 时区：%s\n- 桌面/会话：%s / %s\n- 根文件系统：%s\n", s.System.Timezone, s.System.Desktop, s.System.Session, s.System.Filesystem)
	agent.WriteString("\n## 计划与结果\n\n")
	fmt.Fprintf(&agent, "- 运行 ID：%s\n- 计划组件：%s\n", s.State.RunID, strings.Join(s.Plan.Selected, ", "))
	statusNames := make([]string, 0, len(counts))
	for status, count := range counts {
		statusNames = append(statusNames, fmt.Sprintf("%s=%d", status, count))
	}
	sort.Strings(statusNames)
	fmt.Fprintf(&agent, "- 状态计数：%s\n", strings.Join(statusNames, ", "))

	for _, module := range states {
		if module.Status != domain.StatusFailedRecoverable && module.Status != domain.StatusFailedFatal && module.Status != domain.StatusBlockedDependency {
			continue
		}
		fmt.Fprintf(&agent, "\n### %s\n\n- 状态：%s\n- 失败阶段：%s\n- 退出码：%d\n- 错误：%s\n", module.ID, module.Status, module.Phase, module.ExitCode, redact(module.Error))
		if excerpt := logExcerpt(module.LogPath, 40); excerpt != "" {
			agent.WriteString("\n```text\n" + excerpt + "\n```\n")
		}
	}
	agent.WriteString("\n## 安全的下一步\n\n先阅读组件日志和 `resolved-plan.json`。优先运行只读探测或单组件重试；涉及文件系统、启动项、显示管理器和快照回滚时，必须再次取得用户确认。\n")
	return atomicWrite(filepath.Join(s.RunDir, "agent-context.md"), []byte(agent.String()), 0o600)
}

func orderedStates(values map[string]domain.ModuleState) []domain.ModuleState {
	result := make([]domain.ModuleState, 0, len(values))
	for _, value := range values {
		result = append(result, value)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result
}

func logExcerpt(path string, limit int) string {
	content, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	lines := strings.Split(strings.TrimSpace(string(content)), "\n")
	if len(lines) > limit {
		lines = lines[len(lines)-limit:]
	}
	return redact(strings.Join(lines, "\n"))
}

func redact(value string) string {
	for _, pattern := range secretPatterns {
		value = pattern.ReplaceAllString(value, `${1}[REDACTED]`)
	}
	return value
}

func markdownCell(value string) string {
	value = strings.ReplaceAll(redact(value), "|", "\\|")
	value = strings.ReplaceAll(value, "\n", " ")
	return value
}
