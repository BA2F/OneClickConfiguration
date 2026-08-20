# 错误、恢复与诊断

## 目标

一个模块失败不能让无关模块全部崩溃。执行器必须保留足够现场，使用户能够查看原因、按模块重试、在重启后继续，或把脱敏诊断包交给 AI Agent 和维护者分析。

“继续执行”不是吞掉错误。系统前置条件、安全保证或包管理器一致性失效时，必须暂停整个计划。

## 运行记录

每次执行建立独立目录，逻辑结构如下：

```text
runs/<run-id>/
├── selection.json
├── system.json
├── resolved-plan.json
├── run-state.json
├── summary.md
├── agent-context.md
├── logs/
│   ├── mirrors.log
│   ├── snapshots.log
│   ├── fonts.log
│   ├── terminal.log
│   └── input-method.log
├── errors/
│   └── <module-id>.json
├── backups/
├── changes/
│   └── manifest.json
└── snapshots.json
```

Linux 优先使用 `$XDG_STATE_HOME`，否则使用 `~/.local/state`。macOS 的状态与日志路径应遵守平台习惯；最终路径由平台适配器决定，但 TUI 必须提供“打开/复制路径”和导出入口。

## 错误分类

### 可恢复模块错误

示例：

- 一个 AUR/Flatpak 应用下载失败。
- Ghostty 配置验证失败。
- Chrome 兼容参数未生效。
- 某个可选字体包暂时不可用。

处理：记录失败，阻塞直接依赖项，继续无依赖模块，并在结果页提供单模块重试。

### 全局致命错误

示例：

- 包管理器数据库损坏或锁状态无法安全确认。
- 根文件系统只读或磁盘空间严重不足。
- 无法获得计划所需权限。
- 快照前置步骤失败，而后续事务要求快照保证。
- 发行版或架构不受支持。
- 重启恢复后系统状态与原计划出现危险偏差。

处理：停止新的修改动作，完成日志与状态落盘，尝试安全清理 sudo 会话，并向用户展示恢复选项。

## 重试语义

v1 CLI 已采用以下恢复入口：

```text
resume <run-id>              从中断点重新探测并继续
retry <run-id> <module-id>   只重试指定模块及必要依赖
diagnose <run-id>            重新运行只读诊断
bundle <run-id>              导出脱敏诊断包
rollback <run-id>            进入配置备份或快照恢复流程
```

当前实现接受运行目录而不是只接受短 ID，以免在多个状态根目录之间误选现场。例如：

```text
oneclick retry "/path/to/runs/<run-id>" terminal.zsh-ghostty-starship
oneclick retry "/path/to/runs/<run-id>" terminal.zsh-ghostty-starship --dry-run
oneclick resume "/path/to/runs/<run-id>"
oneclick diagnose "/path/to/runs/<run-id>"
oneclick bundle "/path/to/runs/<run-id>" [output.tar.gz]
```

`retry`、`resume` 和 `diagnose` 都创建新的运行目录，并在 `recovery.json` 中记录来源，不覆盖原现场。`bundle` 仅打包允许列表中的状态、摘要、错误和日志，并在写入压缩包前再次脱敏。`rollback` 要等配置资产恢复与 Snapper 事务完成后再开放，当前不会提供一个虚假的通用回滚命令。

重试不能简单重复上次命令。执行器先重新运行 `probe`，根据当前真实状态生成缩小后的计划，再执行 `apply` 和 `verify`。

模块清单可使用 `failure_policy: recoverable|fatal`。默认是可恢复：失败项的直接依赖会被阻塞，其他独立组件继续。只有快照安全保证、包管理器完整性等前置模块可以声明 `fatal`；它失败后执行器停止后续修改并把未运行组件写入状态文件。

## AI Agent 诊断包

`agent-context.md` 至少包含：

- 系统、架构、发行版、桌面、会话和文件系统摘要。
- 主程序、模块、资产和外部模块的精确版本/commit。
- 用户选择与最终执行计划。
- 成功、警告、失败、阻塞和未运行模块。
- 失败阶段、退出码、耗时和有限长度日志摘录。
- 已修改文件、备份和 Snapper 快照。
- 安全的重试入口及必须人工确认的操作。
- 已知兼容策略，例如 Chrome 实际运行后端。

诊断包默认只保存在本地，由用户主动分享。AI Agent 不因读取诊断包而自动获得 root 权限或执行回滚的授权。

## 脱敏

日志与诊断导出必须过滤：

- API Token、访问密钥和代理密码。
- Cookie、Git 凭据和 Authorization header。
- SSH 私钥内容。
- 命令行和环境变量中的密码字段。
- 可能含敏感查询参数的 URL。

不得为了诊断而导出整个进程环境。验证图形输入法时，只读取明确允许的 `GTK_IM_MODULE`、`QT_IM_MODULE`、`XMODIFIERS` 等字段。

## 快照与配置备份

Snapper 与配置资产备份互补：

- 用户级配置通常由文件备份恢复。
- 系统包/桌面批量变更使用前置与后置快照。
- Niri/显示管理器、GRUB/驱动/网络分别建立风险事务。
- `/home`、EFI、`/boot` 或独立子卷是否受保护必须以实际探测为准。
- macOS 不提供 Snapper，只使用配置备份和变更清单。

部分失败的事务标记为 `success_with_warnings` 或 `failed_recoverable`，不能创建一个没有说明的“成功后置快照”。是否保留部分变更、完成修复后再建后置快照，或回滚，应由事务策略和用户选择决定。

## 清理保证

正常退出、取消、常规信号和程序 panic 时必须：

- 恢复终端光标与输入模式。
- 停止 sudo 凭据刷新。
- 使当前 sudo 凭据失效。
- 关闭日志并原子写入运行状态。
- 保留备份，不在失败清理中删除诊断证据。

无法捕获的 `SIGKILL` 或断电场景依靠原子状态文件、幂等模块和 sudo 凭据自然超时恢复，不能依赖退出 trap 才维持系统安全。
