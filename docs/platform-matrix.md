# 平台与功能矩阵

## 支持级别

- **目标稳定**：架构已确认，仍需实现和虚拟机/真机验证后才能正式标记稳定。
- **实验性**：允许用户选择，但必须显示风险、已知限制和回退方式。
- **外部**：由独立上游项目控制，不享受内部模块相同的验证粒度。
- **不适用**：平台上没有对应能力或产品范围明确不支持。

## 总体矩阵

| 能力 | Arch | Debian | Ubuntu | Fedora | macOS |
|---|---|---|---|---|---|
| 系统与架构检测 | 目标稳定 | 目标稳定 | 目标稳定 | 目标稳定 | 目标稳定 |
| 包管理基础 | pacman | apt | apt | dnf | Homebrew（缺失时固定官方安装器） |
| Asia/Shanghai 镜像测速 | 目标稳定 | 目标稳定 | 目标稳定 | 目标稳定 | Homebrew 单独适配 |
| 基础中英/CJK/Emoji 字体 | 目标稳定 | 目标稳定 | 目标稳定 | 目标稳定 | 补充字体，不替换系统字体 |
| JetBrains Mono Nerd Font | 目标稳定 | 目标稳定 | 目标稳定 | 目标稳定 | 目标稳定 |
| Font Awesome | 目标稳定 | 目标稳定 | 目标稳定 | 目标稳定 | 目标稳定 |
| Linux TTY Terminus | 目标稳定 | 目标稳定 | 目标稳定 | 目标稳定 | 不适用 |
| Zsh + Ghostty + Starship | 目标稳定 | 目标稳定 | 目标稳定 | 目标稳定 | 目标稳定 |
| Fcitx5 + Rime | 目标稳定 | 目标稳定 | 目标稳定 | 目标稳定 | 不适用 |
| 鼠须管 + Rime | 不适用 | 不适用 | 不适用 | 不适用 | 目标稳定 |
| Snapper/Btrfs | 目标稳定 | 检测通过后启用 | v1 默认不提供 | 检测通过后启用 | 不适用 |
| Niri + DMS | 由 SHORiN 或内部方案 | 目标稳定 | 实验性 | 实验性 | 不适用 |
| SHORiN Arch 一键配置 | 外部 | 不适用 | 不适用 | 不适用 | 不适用 |

所有“目标稳定”都表示设计目标，而不是当前已有可用代码。

## 当前实现状态（2026-08-20）

| 组件 | Arch | Debian | Ubuntu | Fedora | macOS |
|---|---|---|---|---|---|
| 系统诊断/计划/恢复 | 已实现，待 VM | 已实现，待 VM | 已实现，待 VM | 已实现，待 VM | 本机 dry-run 已验证 |
| 字体 + Fontconfig | 已实现，待 VM | 已实现，待 VM | 已实现，待 VM | 已实现，待 VM | Homebrew 探测已验证 |
| Linux TTY | 已实现，待 VM | 已实现，待 VM | 已实现，待 VM | 已实现，待 VM | 不适用 |
| Zsh + Starship 配置 | 已实现，待 VM | 已实现，待 VM | 已实现，待 VM | 已实现，待 VM | dry-run 已验证 |
| Ghostty 安装 | Arch `extra`，待 VM | 仓库优先/官网收录社区 `.deb` 回退，实验性 | 仓库优先/官网收录社区 `.deb` 回退，实验性 | 官网收录 COPR，实验性 | 官方 Homebrew cask，待 apply 验证 |
| Fcitx5/鼠须管前端 | 已实现，待 VM | 已实现，待 VM | 已实现，待 VM | 已实现，待 VM | Homebrew 探测已验证 |
| 三种 Rime 方案 | 已实现，待真机 | 已实现，待真机 | 已实现，待真机 | 已实现，待真机 | 已实现，待 apply |
| 桌面会话/Chromium 兼容 | 已实现，待各桌面 | 已实现，待各桌面 | 已实现，待各桌面 | 已实现，待各桌面 | 不适用 Linux 变量 |
| Niri + DMS | 交给 SHORiN 外部模块 | 固定源码内部组件，待复验 | 26.04+ 实验性 | COPR 实验性 | 不适用 |

Linux Nerd Font 和缺少仓库包时的 Starship 使用固定 release 及 SHA-256。Ghostty 优先使用发行版或官方包；没有官方包时允许采用 Ghostty 官网列出的安装渠道或命令。当前 Debian/Ubuntu 回退固定官网收录的社区 `.deb` 版本和 SHA-256，Fedora 使用官网收录的 COPR；不执行无法复现的浮动 `HEAD` 管道脚本。锁定值在 `locks/downloads.env`。

## 统一默认项

### Terminal

所有支持平台默认提供：

```text
Zsh + Ghostty + Starship
```

Arch 选择 SHORiN 时，TUI 必须说明 SHORiN 还可能配置 Kitty + Fish。两套方案允许并存，不自动替用户决定默认终端或默认 shell；最终计划显示各自会修改的文件。

### 字体

Linux 默认安装：

- Liberation 或平台等价英文字体。
- Noto Sans/Serif。
- Noto CJK SC。
- Noto Color Emoji。
- JetBrains Mono Nerd Font。
- Font Awesome。
- Terminus TTY 字体。

macOS 保留系统中英文字体与 Apple Color Emoji，默认只补充 JetBrains Mono Nerd Font 和 Font Awesome；Noto CJK 可作为一致性选项。

Font Awesome 在各发行版版本可能不同。项目自身配置优先使用经过验证的 Nerd Font 图标；如果资产必须依赖特定 Font Awesome 码位，需要固定兼容版本并附许可证。

### 输入法方案

默认：

```text
万象全拼标准版 + 万象语法模型
```

可选：

- 雾凇拼音 + 万象语法模型。
- 万象小鹤双拼。

Linux 前端为 Fcitx5，macOS 前端为鼠须管。TUI 将三个方案作为 `rime.scheme` 单选组，选择新方案会自动取消旧方案；命令行 `--select all` 也只选择默认成员。万象 LTS 语法模型约 401 MiB，安装前要求至少 1 GiB 可用空间。

## 输入法桌面兼容策略

| 环境 | 默认方向 | 关键约束 |
|---|---|---|
| X11/XWayland | Fcitx GTK/Qt/XIM 模块 | 设置 `XMODIFIERS`，按工具包设置模块 |
| KDE Wayland | KDE 虚拟键盘启动 Fcitx5 | 不全局硬写 GTK/Qt 模块；旧应用单独兼容 |
| GNOME Wayland | Fcitx5 自启动，Qt 单独适配 | Chrome 优先提供 XWayland 兼容方案；Kimpanel 可选 |
| Niri Wayland | 标准图形会话/XDG Autostart | Qt 新版优先 Wayland 后回退 Fcitx；保留 xwayland-satellite |
| macOS | 鼠须管输入源 | 不设置任何 Linux 输入法环境变量 |

Chrome/Chromium 提供三种策略：自动兼容、原生 Wayland、XWayland 兼容。兼容策略根据桌面、浏览器版本、实际 Ozone 后端和 text-input 支持决定，不能向所有系统写入同一组参数。

## 平台特有流程

### Arch

- 可选内部模块，也可选择外部 SHORiN。
- SHORiN 默认固定验证提交；高级选项使用上游最新版。
- SHORiN 可能自动重启，主程序必须保存状态并在重启后恢复第二阶段。
- Snapper、GRUB 快照启动和 Btrfs Assistant 分开建模。
- GRUB 主题、驱动、网络后端和双系统支持属于专家/高风险选项。

### Debian

- 先检测根文件系统、Btrfs 子卷和 Snapper 现状。
- 文件系统布局应由安装系统阶段完成，本项目不自动重分区。
- 满足前置条件时配置 Snapper 的前后快照与恢复入口。
- 参考 Debian Niri 项目与 shorin-dms-niri，重新实现 Niri + DMS 内部模块。
- 输入法优先利用 `im-config`，再结合实际桌面调整。

### Ubuntu

- v1 不默认提供 Snapper/Btrfs 流程；未来可在真实 Btrfs 安装场景验证后扩展。
- Niri + DMS 标记实验性。
- Terminal、字体和输入法作为主要稳定目标。
- 与 Debian 共享能力时仍使用独立 Ubuntu 适配判断，不能仅依赖 `ID_LIKE=debian`。

### Fedora

- 检测默认 Btrfs 布局是否满足 Snapper 前置条件。
- Niri + DMS 初期标记实验性。
- 输入法优先使用 Fedora 原生选择/会话工具，避免与 GNOME 默认输入法状态冲突。
- 软件包、SELinux、服务和桌面会话必须通过 Fedora 专项验证。

### macOS

- 不提供 Snapper、TTY 或 Niri。
- 提供 Terminal、补充字体和鼠须管 Rime 方案。
- Homebrew 是否存在、固定官方安装器及 Command Line Tools 前置条件必须在计划预览中说明。
- 鼠须管首次安装后可能需要注销重新登录，运行状态应标记为等待重新登录而不是失败。

## 尚未确定

- 每个平台的最低支持版本。
- Ubuntu Btrfs/Snapper 进入正式范围的条件。
- Fedora Niri/DMS 从实验性提升为稳定所需的验证清单。
- ARM Linux 是否与 x86_64 同期达到稳定支持。
