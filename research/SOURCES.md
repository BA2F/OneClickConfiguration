# 上游调研来源

本文件记录架构讨论所依据的上游项目和当时分析的提交。`research/upstreams/` 可用于本地克隆和差异分析，但不应直接进入发行包；复制代码或资产前必须再次核对许可证和最新上游状态。

## 1. SHORiN Arch Linux 指南

- 仓库/文档：[SHORiN-KiWATA/Shorin-ArchLinux-Guide](https://github.com/SHORiN-KiWATA/Shorin-ArchLinux-Guide)
- 目标文档：[一键配置桌面环境](https://github.com/SHORiN-KiWATA/Shorin-ArchLinux-Guide/blob/main/wiki/archlinux/%E4%B8%80%E9%94%AE%E9%85%8D%E7%BD%AE%E6%A1%8C%E9%9D%A2%E7%8E%AF%E5%A2%83.md)
- 分析提交：`91d84cf`
- 用途：理解 SHORiN Arch 安装流程、快照思路和用户说明。

## 2. SHORiN Arch Setup

- 仓库：[SHORiN-KiWATA/shorin-arch-setup](https://github.com/SHORiN-KiWATA/shorin-arch-setup)
- 分析提交：`76feeb6`
- 技术形态：Bash 引导 + Bash 主安装器 + fzf TUI。
- 采用思想：阶段化、类别选择、镜像、快照、应用初始化、单包重试、失败清单。
- 不直接采用：root 主流程、临时/永久 NOPASSWD、激进网络清理、无条件配置覆盖。
- 集成策略：默认固定验证提交，高级选项使用上游最新版。

## 3. Debian Niri Setup

- 仓库：[Zetan0120/debian-niri-setup](https://github.com/Zetan0120/debian-niri-setup)
- 分析提交：`5fd9934`
- 用途：Debian 原生安装 Niri + DMS、独立 Niri 会话及对 SHORiN 配置的适配思路。
- 结论：不能直接运行 Arch/pacman 专用的 SHORiN 安装器；应重新实现平台适配器。

## 4. SHORiN DMS Niri

- 仓库：[SHORiN-KiWATA/shorin-dms-niri](https://github.com/SHORiN-KiWATA/shorin-dms-niri)
- 分析提交：`26a72af`
- 用途：Niri/DMS、Kitty/Fish/Starship、Fcitx5、Vim、GTK、Thunar、Fuzzel、btop、cava、mpv 等配置资产参考。
- 结论：只导入许可证允许且经过平台验证的资产；默认 Terminal 不随其改成 Kitty + Fish。

## 5. Terminal Setup 上游

- 仓库：[lewislulu/terminal-setup](https://github.com/lewislulu/terminal-setup)
- 分析提交：`9e2c899`
- 用途：macOS、Debian/Ubuntu、WSL 的 Ghostty + Zsh + Starship 安装与配置参考。
- 结论：安装逻辑重新进入统一模块，个性化配置抽到独立资产。

## 6. Terminal Setup Arch 扩展

- 仓库：[BA2F/terminal-setup](https://github.com/BA2F/terminal-setup)
- 分析提交：`fd50e593`（Arch 支持分支）
- 备注：分析时默认 main 与上游版本一致，Arch 变更位于单独分支。
- 用途：pacman/Arch 平台适配参考。

## 外部资料

输入法、Chrome/Chromium、Niri、TTY 与字体的具体兼容规则应优先依据项目官方文档和上游源码，并在实现时记录读取日期与适用版本。当前设计已参考：

- [Fcitx5 Wayland 指南](https://fcitx-im.org/wiki/Using_Fcitx_5_on_Wayland/en)
- [Fcitx5 设置指南](https://fcitx-im.org/wiki/Setup_Fcitx_5)
- [Niri 集成文档](https://github.com/YaLTeR/niri/wiki/Integrating-niri)
- [Chromium Ozone switches](https://chromium.googlesource.com/chromium/src/%2B/lkgr/ui/ozone/public/ozone_switches.cc)
- [鼠须管](https://github.com/rime/squirrel)
- [Debian Fcitx5](https://wiki.debian.org/I18n/Fcitx5)
- [systemd-vconsole-setup](https://man.archlinux.org/man/systemd-vconsole-setup.8)
- [Debian console-setup](https://manpages.debian.org/trixie/console-setup/console-setup.5.en.html)

## 实现期新增核对（2026-08-20）

- [Ghostty Binaries and Packages](https://ghostty.org/docs/install/binary)：确认 macOS 官方二进制/Homebrew、Arch `extra`，以及官网收录的 Snap、Fedora COPR 和 Ubuntu/Debian 社区构建渠道。Ghostty 官方只直接发布 macOS 预编译包。
- [Homebrew install](https://github.com/Homebrew/install)：macOS 缺失包管理器时使用官方安装器；当前固定提交 `cced90146ea6d3057c03a636b668fef177415eb3`，下载内容以 `locks/downloads.env` 的 SHA-256 校验后执行。
- [Ghostty Configuration](https://ghostty.org/docs/config) 与 [Option Reference](https://ghostty.org/docs/config/reference)：确认 `config.ghostty`、字体、主题、透明度、剪贴板和 shell integration 资产语法。
- [Starship Configuration](https://starship.rs/config/)：确认 `starship.toml` schema、palette、format 和模块字段。
- [Starship v1.26.0](https://github.com/starship/starship/releases/tag/v1.26.0)：锁定 Linux amd64/arm64 musl 二进制及发布资产 SHA-256。
- [Nerd Fonts v3.5.0](https://github.com/ryanoasis/nerd-fonts/releases/tag/v3.5.0)：锁定 JetBrainsMono `tar.xz` 及发布资产 SHA-256。
- [mkasberg/ghostty-ubuntu](https://github.com/mkasberg/ghostty-ubuntu)：核对提交 `6e93ad7bb4994e02c8fc18ab2e64c9d5ba8cece9`。官网列出的浮动安装脚本最终下载最新 `.deb`；本项目没有复制或直接执行该脚本，而是固定其 `1.3.1-0-ppa2` 发布资产及各平台 SHA-256。该社区仓库未提供独立 LICENSE 文件，所以只把它作为下载渠道参考，不复制其源码。
- [Fedora Terminus](https://packages.fedoraproject.org/pkgs/terminus-fonts/terminus-fonts-console/)、[Font Awesome](https://packages.fedoraproject.org/pkgs/fontawesome-fonts/fontawesome-fonts-all/) 和 [JetBrains Mono](https://packages.fedoraproject.org/pkgs/jetbrains-mono-fonts/jetbrains-mono-fonts-all/)：核对 Fedora 包名。
- [Fcitx5 Wayland 指南](https://fcitx-im.org/wiki/Using_Fcitx_5_on_Wayland/en)：核对 KDE、GNOME、其他 Wayland 会话的环境变量边界，以及 Chromium 原生 Wayland/XWayland 参数。实现不统一改写浏览器启动器。
- [Fedora fcitx5](https://packages.fedoraproject.org/pkgs/fcitx5/fcitx5/)、[fcitx5-rime](https://packages.fedoraproject.org/pkgs/fcitx5-rime/fcitx5-rime/)、[fcitx5-gtk](https://packages.fedoraproject.org/pkgs/fcitx5-gtk/fcitx5-gtk/) 和 [fcitx5-qt](https://packages.fedoraproject.org/pkgs/fcitx5-qt/fcitx5-qt/)：核对 Fedora 43–45 包可用性。
- [万象拼音](https://github.com/amzxyz/rime-wanxiang)：固定标准版 `v17.5.4` 发布资产，许可证 CC-BY-4.0；全拼与小鹤双拼通过上游 `wanxiang_algebra` patch 切换。
- [万象语法模型](https://github.com/amzxyz/RIME-LMDG/releases)：固定 LTS `wanxiang-lts-zh-hans.gram`，约 401 MiB。
- [雾凇拼音](https://github.com/iDvel/rime-ice)：固定提交 `c398c0d4526b012cb3b306f792089abed13e0413`，许可证 GPL-3.0-only，并按上游 recipe 接入万象语法模型。
- [Niri v26.04](https://github.com/niri-wm/niri/releases/tag/v26.04)：Debian 源码回退固定到该版本及源码包 SHA-256；Niri 为 GPL-3.0-or-later。
- [Niri Getting Started](https://github.com/niri-wm/niri/wiki/Getting-Started)：核对 Fedora COPR 与 Ubuntu PPA 的 Niri + DMS 快速安装渠道。
- [DMS Installation](https://github.com/AvengeMedia/DankLinux-Docs/blob/master/docs/dankmaterialshell/installation.mdx)：核对 Fedora、Debian 与 Ubuntu 当前包渠道和最低支持范围。
- `debian-niri-setup@5fd9934` 源码包 SHA-256 为 `ee1cb6c…083e`；`shorin-dms-niri@26a72af` 为 `2d0420d…e884`。两仓库根目录未发现 LICENSE，本项目因此不把其文件直接打入发行包，仅由用户选择模块后固定下载和转换。

实现期下载锁位于 `locks/downloads.env`。更新锁必须同时更新版本、URL、SHA-256、读取日期并重新运行静态测试；不得只把 URL 改回 `latest`。

## 更新规则

- 重新分析上游时追加新提交和结论，不静默替换旧记录。
- 固定提交进入运行锁文件之前必须通过目标平台验证。
- 上游 main 发生变化不自动改变默认安装版本。
- 复制资产前记录许可证、原路径和本项目修改。
