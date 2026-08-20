# SHORiN 借鉴与集成

## 上游结构

已分析的 SHORiN Arch 配置项目是 Bash 引导 + Bash 主安装器 + fzf TUI，不是编译程序。引导脚本下载源码并用 sudo 启动 root 主流程，`install.sh` 通过 ANSI 样式和 fzf 完成桌面选择，后续按阶段调用 Bash 脚本。

部分桌面脚本为目标用户临时创建 `NOPASSWD: ALL` sudoers 文件并在常规退出时删除；用户设置阶段还建立 pacman/systemctl/sudoedit 的长期免密规则。本项目学习一次认证体验，但不复制这些权限策略。

## SHORiN 覆盖的能力

- 默认编辑器检测、Vim 配置和可选 LazyVim/Neovim。
- multilib、locale、中英/CJK/Emoji/Nerd/Icon 字体与 TTY 字体。
- archlinuxcn、自定义仓库、yay/paru。
- 用户、用户组、sudoers、XDG 目录和环境。
- Btrfs、Snapper、grub-btrfs、Btrfs Assistant。
- PipeWire、蓝牙、电源管理和 GPU 驱动。
- Fcitx5、Rime 和雾凇输入法。
- Windows 双系统检测、os-prober、GRUB 主题。
- KDE、GNOME、Niri/DMS 和多个 Quickshell 桌面方案。
- 官方仓库、AUR、Flatpak 应用选择。
- 虚拟化、Wine、Lutris、Steam、MangoHud。
- Firefox、MangoHud、LazyVim 等应用级初始化。
- 单个 AUR 软件重试和失败软件列表。

## 值得采用的思想

- 先检测、再选择、分阶段执行。
- TUI 对软件按类别单选/多选。
- 明确区分 root 操作与目标用户配置。
- 安装包之后继续完成应用初始化。
- 按中国大陆网络环境调整镜像策略。
- 既有配置先备份。
- 单个应用失败不阻断所有应用。
- 最终生成可读的失败清单和使用说明。
- 桌面环境是软件、配置、服务、会话和验证的组合，不只是包列表。

## 不直接复制的做法

- 整个内部主程序长期以 root 运行。
- 临时或永久的广泛 NOPASSWD 规则。
- 删除现有 NetworkManager 连接。
- 未经独立计划和确认修改 GRUB、网络或驱动。
- 用递归复制覆盖整个用户配置目录。
- 把个人 Vim 键位偏好作为唯一默认。
- 只依赖退出 trap 清理安全关键状态。
- 将所有发行版逻辑耦合到 pacman/Arch。

## 外部模块策略

Arch TUI 提供：

1. **验证固定版本（默认）**：运行项目锁定并测试过的 SHORiN commit。
2. **上游最新版（高级）**：下载当时上游 main，显示未验证和不可复现警告。

调用前记录：来源、commit、校验值、用户选择和外层快照信息。SHORiN 接管终端后，本项目不模拟其内部进度；上游退出或自动重启后，根据运行记录恢复后续模块。

当前实现提供两个互斥组件：

- `external.shorin-fixed`：固定提交 `76feeb6`，固定 codeload 源码包 SHA-256，推荐。
- `external.shorin-latest`：高级实验项，首次浅克隆 main 并立即记录实际 commit；后续重试复用运行目录，不再次漂移。

两者都把交互输入和输出连接到当前终端，并同时保留外层日志。上游安装器最后的 `systemctl reboot` 由发行包内的最小 PATH wrapper 拦截，其余 `systemctl` 命令转交 `/usr/bin/systemctl`；主执行器先保存状态并标记 `waiting_for_reboot`，再由用户决定何时重启。该行为差异在计划和日志中明确展示。

当默认 Terminal 同时选中时，明确说明 SHORiN 可能配置 Kitty + Fish，而本项目配置 Zsh + Ghostty + Starship。两者可并存，用户决定默认项。

## Vim/编辑器结论

编辑器能力进入独立“终端与开发”分类：

- 已有编辑器时默认保持。
- 完全没有编辑器时建议最小 Vim。
- 提供 Vim 基础、SHORiN 风格、Neovim 基础和 LazyVim。
- SHORiN 风格 `.vimrc` 的行号、搜索、持久撤销和 Fcitx5 联动可以作为可选资产。
- 改写 `y/x/p` 到系统剪贴板会改变核心习惯，必须显式标注。
- LazyVim 首次插件同步是延迟阶段，不能在网络安装结束前宣称完整可用。
