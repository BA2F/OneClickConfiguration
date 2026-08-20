# Niri + DMS 桌面设计

## 目标

在 Debian 上提供独立的 Niri + DMS 会话，并参考 `debian-niri-setup` 与 `shorin-dms-niri` 部署美化配置。该会话只绑定 Niri，不接管 KDE graphical session；已有 KDE/GNOME 应能继续选择登录。

Ubuntu 与 Fedora 使用相同模块接口但独立平台适配器，初期标记实验性。Arch 可以使用内部方案，也可以交给外部 SHORiN。

## 模块内部阶段

```text
probe
├── 发行版、版本、架构
├── 当前桌面和显示管理器
├── Wayland、GPU、Portal、systemd user session
├── 已有 Niri/DMS 配置
└── Btrfs/Snapper 事务条件

apply
├── 安装 Niri 与 xwayland-satellite
├── 安装 Portal、认证代理和桌面基础依赖
├── 安装/部署 DMS
├── 部署 Niri/DMS 配置资产
├── 配置独立 session desktop entry
├── 配置输入法桌面集成
└── 配置用户级启动方式

verify
├── Niri 配置可解析
├── DMS 可启动
├── session entry 存在且不覆盖其他桌面
├── Portal 与认证代理组合正确
├── Fcitx5/Rime 策略匹配 Niri
└── 重新登录后的实际会话烟雾测试
```

当前实现为 `desktop.niri-dms` 可选组件：

- Debian 12/13：固定 `debian-niri-setup@5fd9934` 的平台安装逻辑；Niri 源码固定 `v26.04`，不允许参考脚本重新 clone 浮动 main。
- Ubuntu：仅接受官方当前覆盖范围内的 26.04+，通过 DMS 官方 Launchpad PPA，始终标记实验性。
- Fedora：按 Niri/DMS 官方快速入门使用 `avengemedia/dms` COPR，始终标记实验性。
- SHORiN 美化：运行时下载固定 `shorin-dms-niri@26a72af`，核对 SHA-256 后只提取 Niri 相关配置；不把上游 Kitty/Fish/Starship、Vim 或 Fcitx 用户目录带入本项目。

三份固定源码包及哈希位于 `locks/downloads.env`。参考项目和 SHORiN DMS 仓库没有提供可识别的根目录许可证文件，因此本项目不复制并发布其文件；安装时由用户选择的模块下载固定上游资产并部署。

## 共存原则

- 不把 Niri 写成 KDE 的 graphical-session 子会话。
- 不替换用户已有 KDE、GNOME 或其他 session 文件。
- 不擅自修改用户默认显示管理器；确需修改时作为独立高风险选项。
- DMS 启动只属于 Niri 会话，避免在 KDE/GNOME 重复启动。
- Portal 组合按 Niri 实际需求配置，避免多个后端同时争用。
- xwayland-satellite 保留给 X11 应用、游戏和输入法回退。

当前部署会先禁用 DMS 用户级通用 enable，再建立 `niri.service.wants/dms.service`；不会设置默认显示管理器或默认会话。niri 与 dms 的 systemd drop-in 只作用于对应服务，KDE/GNOME 不继承其 Qt/Wayland 变量。

## 配置来源

`shorin-dms-niri` 提供 Niri、DMS、Kitty、Fish、Starship、Fcitx5、Vim、GTK、Thunar、Fuzzel、btop、cava、mpv 和其他桌面资产。内部模块只选取与 Niri/DMS 会话明确相关、许可证允许且经过平台验证的部分；Terminal 默认仍是本项目的 Zsh + Ghostty + Starship。

复制的资产必须进入本项目 `assets/`，记录来源提交、修改和许可证。不能在运行时从浮动 main 分支直接覆盖用户配置。

由于上游资产许可状态不足以直接再分发，当前发行包只包含本项目原创的 systemd drop-in、动态输出模板和使用说明。固定上游 Niri 配置在运行时下载并经以下确定转换后，交给通用资产部署器逐文件备份和 overlay：

- 禁用重复的 DMS/Fcitx、portal-gnome、dsearch、xhost 和 Arch 专用 clipsync 自启。
- DMS 只交给 systemd 的 niri wants 启动。
- Kitty 快捷键切换为 Ghostty。
- 注释 quicksave/quickload、niri-sidebar、shorin-screenrec-menu 等未安装的 Arch 专用快捷键。
- 清空硬编码显示器输出，DMS colors 使用 optional include。

## 输入法

Niri 下输入法由 `input-method.rime` 与桌面集成阶段协作：

- Fcitx5 通过标准图形会话/XDG Autostart 或适当的 systemd user unit 启动。
- 设置 XWayland 所需的 `XMODIFIERS`。
- Qt 新版本优先 Wayland 后回退 Fcitx；Qt5/旧应用按需使用 Fcitx 模块。
- SDL 与 Kitty/GLFW 变量按应用需求设置。
- GTK 默认优先标准 Wayland text-input，验证失败后使用应用级 Fcitx 回退。
- Chrome 提供自动、原生 Wayland 和 XWayland 兼容三种策略。

输入法变量不写入 `.zshrc`，避免终端有效而桌面菜单启动的应用无效。

## 风险与恢复

存在可用 Snapper 时，Niri/DMS 与显示管理器变更进入独立事务。无 Snapper 时仍备份：

- Niri/DMS 用户配置。
- session desktop 文件。
- Portal 和环境配置。
- 自启动项与 systemd user unit。
- 任何显示管理器配置。

首次执行后如果必须重新登录，状态为 `waiting_for_relogin`。只有实际会话验证通过后才标记完整成功。

## 实验性平台

Ubuntu/Fedora 提升为稳定前必须分别验证包来源、Portal、显示管理器、SELinux（Fedora）、输入法、Chrome、GPU 和卸载恢复。不能因为 Debian 适配器可以运行就宣布兼容。
