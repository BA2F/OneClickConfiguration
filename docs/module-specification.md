# 模块规范

## 状态

本文记录已接受的模块原则，并给出实现前需要验证的 v1 契约草案。字段名和 JSON 结构可以在首个原型中调整，但模块语义、幂等要求和错误隔离原则已经确定。

## 模块接口

内部模块只向执行器暴露四种行为：

| 行为 | 是否修改系统 | 目的 |
|---|---:|---|
| `probe` | 否 | 判断平台支持、当前状态、缺失能力和风险前置条件 |
| `apply` | 是 | 将系统收敛到用户确认的目标状态 |
| `verify` | 否 | 检查最终可观察结果并返回证据 |
| `rollback` | 可选 | 恢复模块无法由通用资产部署器或 Snapper 恢复的改动 |

计划生成、依赖排序、通用文件备份、命令日志和重试由主执行器负责，不要求每个模块重复实现。

## 模块清单草案

```yaml
schema: 1
id: terminal.zsh-ghostty-starship
name: Zsh + Ghostty + Starship
category: terminal
risk: user-config

platforms:
  linux: [arch, debian, ubuntu, fedora]
  darwin: [macos]

requires:
  - font.terminal.nerd
provides:
  - shell.zsh
  - terminal.ghostty
  - prompt.starship
conflicts: []

privilege: mixed
failure_policy: recoverable
reboot: false
relogin: false
assets:
  - terminal/zsh/default
  - terminal/ghostty/default
  - terminal/starship/default
```

实现前还要为清单增加版本、许可证、下载来源、实验性标记和选项 schema；这些字段尚未定稿。

## 平台适配器

只有在行为确实跨平台变化时才建立适配器 seam，例如：

- 包管理器：pacman、apt、dnf、Homebrew。
- 服务管理：systemd user/system、macOS 原生机制。
- TTY：`vconsole.conf` 与 Debian `console-setup`。
- 输入法启动：KDE 虚拟键盘、`im-config`、`imsettings`、XDG Autostart、鼠须管。
- 配置路径：Linux XDG 与 macOS Library。

纯粹的模块业务规则不应复制进每个适配器。能力映射集中维护，例如：

```text
font.emoji
├── Arch           → noto-fonts-emoji
├── Debian/Ubuntu → fonts-noto-color-emoji
├── Fedora         → google-noto-color-emoji-fonts
└── macOS          → 系统字体或可选 Homebrew cask
```

## 标准结果

模块每个阶段返回结构化结果，至少包含：

```json
{
  "module": "terminal.zsh-ghostty-starship",
  "phase": "verify",
  "status": "success",
  "changed": true,
  "summary": "Terminal configuration is active",
  "evidence": [],
  "warnings": [],
  "error": null,
  "needs_relogin": false,
  "needs_reboot": false
}
```

Shell 适配器不得把彩色人类文本作为唯一返回值。详细 stdout/stderr 进入日志，机器结果进入标准结果文件或标准输出通道；具体传输方式在首个执行器原型中决定。

当前执行器记录每个阶段的日志、退出码和耗时。适配器非零退出默认产生 `failed_recoverable`；清单显式声明 `failure_policy: fatal` 时产生 `failed_fatal` 并停止后续修改。超时统一记为退出码 `124`。执行器通过每个阶段独立的 `OCC_RESULT_FILE` 接收结构化 JSON，跨 probe/apply/verify 聚合 `changed`、摘要、警告、重新登录和重启要求；不能以退出码零代替最终验证证据。

互斥配置方案可以声明 `selection_group`。TUI 使用单选交互，`--select all` 只采用该组的默认成员；计划器仍以 `conflicts` 做最终安全检查，防止显式命令行同时选择冲突方案。

`order` 只用于没有依赖关系的顶层组件优先级，不能越过 `requires`。`finalize: true` 让已成功 apply/verify 的组件在整次运行末尾获得一次反向顺序的 `finalize` 调用；当前用于 Snapper 收尾快照。`interactive: true` 让外部 TUI 同时连接用户终端与现场日志，普通适配器仍只写日志。

## 状态集合

```text
pending
running
success
success_with_warnings
skipped_by_user
skipped_unsupported
blocked_by_dependency
failed_recoverable
failed_fatal
waiting_for_relogin
waiting_for_reboot
rolled_back
```

独立模块发生 `failed_recoverable` 时，其他无依赖模块继续执行；依赖失败项的模块标记为 `blocked_by_dependency`。只有系统前置条件或安全保证失效时才使用 `failed_fatal`。

## 幂等和所有权

每个模块必须满足：

- 重复运行不会重复添加仓库、环境变量、桌面启动项或 shell 片段。
- 先探测当前状态，再决定安装、修复或无需变更。
- 只修改清单声明拥有或由用户明确授权接管的文件。
- 所有覆盖操作使用配置资产部署器并记录备份与哈希。
- 包已安装但配置缺失时只修复配置；配置存在但包缺失时只补包。
- 验证失败不能把安装阶段的退出码零当成最终成功。

## 风险级别

```text
read-only       只读检测
user-config     用户配置，可由文件备份恢复
system-package  系统包和服务
filesystem      子卷、Snapper、挂载相关
boot            GRUB、EFI、快照启动项
network         软件源、网络后端和连接配置
driver          GPU/内核驱动
external        外部模块接管执行流程
```

`filesystem`、`boot`、`network`、`driver` 和 `external` 必须在计划预览中单独标识，执行前提供额外确认与恢复说明。

## 初始模块目录

```text
fonts.base
terminal.zsh-ghostty-starship
editor.vim
editor.neovim
editor.lazyvim
input-method.rime
snapshots.snapper
desktop.niri-dms
external.shorin-arch
apps.catalog
```

编辑器在 TUI 中属于“开发工具”，不与默认 Terminal 强制捆绑。若系统已有编辑器，默认保持；完全没有可用编辑器时可建议最小 Vim。LazyVim 始终是可选项。
