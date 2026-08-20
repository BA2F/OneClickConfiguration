# OneClickConfiguration

[![CI](https://github.com/BA2F/OneClickConfiguration/actions/workflows/ci.yml/badge.svg)](https://github.com/BA2F/OneClickConfiguration/actions/workflows/ci.yml)
[![License: AGPL v3+](https://img.shields.io/badge/License-AGPL_v3%2B-blue.svg)](LICENSE)
[![Status: pre-alpha](https://img.shields.io/badge/status-pre--alpha-orange.svg)](#项目状态与风险)

面向 Arch Linux、Debian、Ubuntu、Fedora 和 macOS 的新系统初始化工具。它通过终端 TUI 让用户勾选需要的组件，预览最终计划，然后按依赖顺序安装并验证。

> [!CAUTION]
> **这不是正式版，而是未经完整实机测试的 pre-alpha 开发预览版。**
>
> 当前代码可能安装或删除软件包、修改软件源、Shell、用户配置、输入法环境、systemd 服务、Snapper 和桌面会话；实验性 Niri/DMS 与外部 SHORiN 模块风险更高。请只在可丢弃虚拟机、备用设备或已经完成可靠备份的系统中测试。不要直接用于生产设备、工作主机或保存重要数据的系统。

## 项目状态与风险

当前版本：`v0.1.0-dev`

| 范围 | 当前状态 |
|---|---|
| Go/Bubble Tea TUI、计划器、日志和恢复机制 | 已实现，自动测试通过 |
| macOS arm64 引导与计划预览 | 已验证，不代表真实安装已验证 |
| Linux/macOS amd64/arm64 发布包 | 已构建并通过 SHA-256 校验 |
| Arch、Debian、Ubuntu、Fedora 完整安装 | **未经完整虚拟机/真机测试** |
| macOS 软件和输入法完整安装 | **未经完整真机测试** |
| Snapper 回滚、Niri/DMS 登录、SHORiN 重启恢复 | **高风险，等待专项测试** |

失败默认按组件隔离，能够继续执行其他无依赖组件，并保留现场日志、备份、单组件重试、断点恢复和脱敏 AI 诊断包。但这些机制不能保证所有系统修改都能自动回滚。

## 支持平台

- Arch Linux（x86_64；SHORiN 外部模块仅支持其上游支持的平台）
- Debian
- Ubuntu
- Fedora
- macOS（Apple Silicon / Intel）

各平台最低版本尚未正式确定。Ubuntu/Fedora 的 Niri + DMS 明确标记为实验性；Ubuntu 默认不启用 Btrfs/Snapper。

## 快速开始

### 1. 克隆仓库

```sh
git clone https://github.com/BA2F/OneClickConfiguration.git
cd OneClickConfiguration
```

### 2. 建议先查看组件和计划

```sh
./bootstrap.sh --list
./bootstrap.sh --select default --plan
```

`--plan` 只解析选择和依赖，不执行模块探测或修改系统。进一步执行只读探测：

```sh
./bootstrap.sh --select default --dry-run
```

### 3. 启动 TUI

```sh
./bootstrap.sh
```

源码仓库中的 [`PREVIEW_VERSION`](PREVIEW_VERSION) 会让引导脚本下载当前预发布包并核对 SHA-256，目标机器不需要 Go。也可以显式固定版本：

```sh
OCC_VERSION=v0.1.0-dev ./bootstrap.sh
```

引导脚本不会使用 `curl | sudo bash`。它只在校验发布包后以普通用户启动主程序；安装阶段需要系统权限时，密码由系统 `sudo` 读取，本项目不读取、不保存密码，并在结束时销毁本次 sudo 缓存。

## TUI 操作

选择页面：

- `↑` / `↓` 或 `j` / `k`：移动。
- `Space`：选择或取消组件。
- `a`：选择当前平台所有可选组件；单选方案仍只保留默认成员。
- `n`：清空选择。
- `Enter`：查看执行计划。
- `q`：退出。

计划页面：

- `d`：只读探测，不修改系统。
- `e` 或 `Enter`：确认执行。
- `b`：返回修改选择。
- `q`：退出。

执行前请逐项阅读风险等级、权限要求、实验性标记和重启/重新登录提示。

## 当前组件

- 系统检测、Asia/Shanghai 镜像处理和基础包管理器。
- 中英/CJK 字体、Emoji、JetBrains Mono Nerd Font、Font Awesome 和 Linux TTY 字体。
- 默认 Terminal：Zsh + Ghostty + Starship。
- Linux Fcitx5 + Rime；macOS 鼠须管。
- 默认万象全拼标准版 + 万象语法模型；可选万象小鹤双拼、雾凇 + 万象语法模型。
- Arch/Debian/Fedora 的 Btrfs/Snapper 安装前后快照事务。
- Debian Niri + DMS；Ubuntu/Fedora 实验性适配。
- Arch SHORiN 固定提交集成，以及明确标记风险的上游最新版选项。

Ghostty 优先使用发行版或官方包；平台没有官方包时，允许采用 Ghostty 官网列出的安装渠道或命令，并尽量固定具体版本和校验值。Arch 同时选择默认 Terminal 与 SHORiN 时，两套终端方案可以并存：本项目配置 Zsh + Ghostty + Starship，SHORiN 可能额外配置 Kitty + Fish。

## 错误、日志与恢复

每次执行结束都会打印“现场记录”绝对路径。常见位置：

- Linux：`~/.local/state/oneclickconfiguration/runs/`
- macOS：`~/Library/Application Support/OneClickConfiguration/state/runs/`

恢复命令：

```sh
./bootstrap.sh retry "/path/to/run" <module-id> --dry-run
./bootstrap.sh retry "/path/to/run" <module-id>
./bootstrap.sh resume "/path/to/run" --dry-run
./bootstrap.sh resume "/path/to/run"
./bootstrap.sh diagnose "/path/to/run"
./bootstrap.sh bundle "/path/to/run" diagnostic.tar.gz
```

提交 Issue 时请优先上传 `bundle` 生成的脱敏诊断包，不要直接公开完整家目录、sudo 输出、浏览器配置或可能包含秘密的第三方日志。

## 开发与检查

源码开发需要 Go 1.25 或更新版本：

```sh
./scripts/check.sh
go run ./cmd/oneclick --list
go run ./cmd/oneclick --select default --plan
```

构建四个平台发布包：

```sh
./scripts/build-release.sh v0.1.0-dev
```

详细设计见 [`docs/`](docs/)，平台状态见 [`docs/platform-matrix.md`](docs/platform-matrix.md)，发布信任链见 [`docs/release.md`](docs/release.md)，已核对的上游来源见 [`research/SOURCES.md`](research/SOURCES.md)。

## 反馈测试结果

Issue 请至少提供：

- 发行版与版本、CPU 架构。
- 桌面环境及 X11/Wayland 会话。
- 文件系统类型；测试 Snapper 时提供 Btrfs 子卷布局。
- 选择的组件和失败阶段。
- 是否是干净安装、虚拟机或真机。
- 脱敏诊断包，以及是否可以复现。

请不要只报告“失败了”，也不要在 Issue 中粘贴密码、令牌、私有软件源凭据或未经检查的完整环境变量。

## 许可证与上游

本项目自有代码、文档和配置资产使用 [GNU Affero General Public License v3.0 or later](LICENSE)。选择 AGPL-3.0-or-later 是为了与 SHORiN Arch Setup 的开源方式保持一致，并确保公开分发或提供网络服务的修改版本继续向用户提供对应源码。

Copyright © 2026 BA2F.

第三方软件、下载资源和配置仍保留各自许可证；详见 [`THIRD_PARTY_NOTICES.md`](THIRD_PARTY_NOTICES.md)。本项目与 SHORiN、Ghostty、Rime、Fcitx、DMS、Niri 等上游项目没有官方隶属或担保关系。

本软件按“原样”提供，不附带任何担保。测试者需要自行评估系统变更、数据损失、无法登录桌面或无法启动系统的风险。
