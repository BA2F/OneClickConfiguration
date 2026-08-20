# 总体架构

## 目标

OneClickConfiguration 面向刚安装完成的系统，提供一个跨 Arch Linux、Debian、Ubuntu、Fedora 和 macOS 的统一配置入口。用户通过 TUI 选择能力，执行器生成确定计划，按风险建立备份或快照，调用平台适配器执行，并对每个模块单独验证。

架构优先保证：可选择、可审查、幂等、可恢复、可诊断和配置资产可独立维护。SHORiN Arch 一键配置作为外部模块保留，不强行改造成内部模块。

## 分层

```mermaid
flowchart TD
    B["POSIX Shell 引导"] --> O["Go + Bubble Tea 执行器"]
    O --> P["计划器与依赖解析"]
    O --> S["运行状态、日志与恢复"]
    O --> M["统一模块接口"]
    M --> A1["Arch 适配器"]
    M --> A2["Debian/Ubuntu 适配器"]
    M --> A3["Fedora 适配器"]
    M --> A4["macOS 适配器"]
    M --> C["配置资产"]
    M --> V["验证"]
    O --> E["外部模块：SHORiN"]
```

### 引导层

引导脚本只负责：

- 识别操作系统和 CPU 架构。
- 选择可达的发行包下载地址。
- 下载与校验固定版本的发行包。
- 将终端控制权交给普通用户身份运行的主程序。

引导脚本不得承担完整 TUI、包安装、配置部署或错误恢复逻辑，也不得把未经校验的远程内容直接管道给 root shell。

### 主执行器

预编译的 Go 程序负责：

- 系统、发行版、桌面、会话和文件系统探测。
- Bubble Tea TUI。
- 配置方案、模块选择、依赖与冲突解析。
- 生成并确认执行计划。
- sudo 凭据会话。
- 命令执行、stdout/stderr 捕获、超时和退出码。
- 运行记录、备份索引、重试、恢复与诊断包。
- 重启或重新登录后的第二阶段恢复。

目标系统不安装 Go 工具链。CI 为 Linux/macOS 的 amd64 与 arm64 架构构建发行产物。只要主程序保持无 CGO 依赖，Linux 发行版可以共享对应架构的程序；平台实际操作仍由适配器决定。

### 模块、适配器、资产和验证

模块向计划器呈现稳定的小接口；平台适配器隐藏包名、配置路径和服务管理差异；配置资产保存可独立修改的美观配置；验证只依据最终可观察状态判断成功。

主程序不得把每个包名和桌面特例写进 TUI。TUI 只认识模块、能力、支持状态、风险和用户选项。

## 建议的仓库结构

```text
.
├── README.md
├── CONTEXT.md
├── cmd/
│   └── oneclick/                 # Go 程序入口；命令名尚未定稿
├── internal/
│   ├── detect/                   # 系统与会话探测
│   ├── planner/                  # 依赖、冲突、风险、事务
│   ├── runner/                   # 命令、权限、日志、超时
│   ├── state/                    # 运行记录与恢复
│   ├── assets/                   # 配置资产部署器
│   └── tui/                      # Bubble Tea 界面
├── modules/
│   ├── fonts/
│   ├── terminal/
│   ├── editor/
│   ├── input-method/
│   ├── snapshots/
│   └── desktop/
├── assets/
│   ├── fonts/
│   ├── terminal/
│   ├── editor/
│   └── input-method/
├── profiles/                     # 最小、桌面、开发、自定义起点
├── rules/                        # 版本化兼容策略与包能力映射
├── docs/
├── research/
│   ├── SOURCES.md
│   └── upstreams/                # 本地调研克隆，默认不纳入发布包
└── tests/
```

这是目标结构，不代表目录已进入实现状态。实现时只按需要创建目录。

## 执行生命周期

```text
detect
→ select
→ resolve
→ preview
→ authenticate
→ backup/snapshot
→ apply
→ verify
→ commit result
→ retry / resume / rollback / export diagnostics
```

### 只读阶段

`detect`、`select`、`resolve` 和 `preview` 不得修改系统。计划中必须包含：模块、平台适配器、来源、版本、依赖、冲突、风险、需要的权限、预计重启/重新登录边界及不受快照保护的路径。

### 修改阶段

执行器先建立配置备份；涉及 Btrfs 系统事务时再建立 Snapper 前置快照。模块必须可重复运行：已达到目标状态时返回成功或无需变更，不得重复追加仓库、环境变量或 shell 初始化片段。

### 验证阶段

安装命令返回零不等于成功。验证必须检查最终结果，例如字体能否被 Fontconfig 解析、Ghostty 配置是否引用存在的字体、Fcitx5 前端是否可用、Snapper 配置与定时器是否正常。

### 重启边界

执行计划遇到 SHORiN 自动重启、桌面会话重新登录或系统重启时，先完整写入运行记录。恢复后重新探测系统，比较环境与原计划；存在危险偏差时暂停并要求用户确认，不能盲目从行号继续。

## 外部模块

SHORiN Arch 一键配置保持自己的 Bash + fzf TUI 和执行流程。主程序只负责：

- 展示它会配置 Kitty + Fish、可能与默认 Terminal 并存的说明。
- 默认下载并校验验证过的固定提交。
- 高级选项允许使用上游最新版。
- 启动前保存本项目运行状态。
- 上游退出或重启后恢复后续阶段。
- 收集能够获得的退出状态和外层日志，但不伪装成内部模块级验证。

## 非目标

- 不把所有发行版强行改造成相同系统布局。
- 不替代 pacman、apt、dnf、Homebrew、Snapper 或桌面原生设置工具。
- 不保存用户密码或长期扩大 sudo 权限。
- 不承诺 Snapper 能恢复 `/home`、EFI 或未包含在快照子卷中的内容。
- 不在未经验证前将 Niri/DMS 标记为所有平台稳定功能。
