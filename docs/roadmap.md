# 实施路线图与未决事项

## 已接受，不再作为开放选择

- 主执行器使用 Go + Bubble Tea，目标机器运行预编译程序。
- 引导层使用极小 POSIX Shell。
- 使用模块、平台适配器、配置资产和验证结构。
- 默认 Terminal 为 Zsh + Ghostty + Starship。
- Arch 可额外运行固定提交的 SHORiN；上游最新版是高级选项。
- Linux 输入法为 Fcitx5 + Rime，macOS 为鼠须管。
- 默认输入方案为万象全拼标准版 + 万象语法模型。
- 基础字体包含中英/CJK、Emoji、JetBrains Mono Nerd Font、Font Awesome；Linux 配置 TTY 字体。
- 认证使用 sudo 凭据缓存，不保存密码或创建 NOPASSWD 规则。
- 错误按模块隔离，保留运行记录、备份、重试和 AI 诊断包。
- 配置资产与安装逻辑分离，并采用冲突感知部署。

## 阶段 0：契约与工程基础

- 已确定项目名 `OneClickConfiguration`、命令 `oneclick` 和 AGPL-3.0-or-later 许可证。
- 已建立 Go module、Bubble Tea TUI、四平台预编译 release 和校验引导。
- 已落地模块 manifest 与标准结果协议。
- 已实现系统探测、计划器、平台适配器、计划预览和 dry-run。
- 已实现运行记录、结构化日志、原子状态写入和脱敏。
- 已实现配置资产部署器、备份和临时文件系统测试。
- 已实现 sudo 一次认证、保活、失效和销毁流程。

完成条件：不安装任何软件，也能对多个模拟平台生成确定计划，安全处理中断并导出诊断包。

## 阶段 1：基础跨平台模块

- 镜像探测与测速。
- 包管理能力 seam：pacman、apt、dnf、Homebrew。
- 基础字体、Fontconfig 与 Linux TTY。
- Zsh + Ghostty + Starship。
- Vim/Neovim 基础选项。
- Linux Fcitx5/Rime 与 macOS 鼠须管。
- 三种 Rime 方案及模型资产。

建议先在 Arch、Debian、macOS 跑通，再补 Ubuntu 与 Fedora；模块接口不能为前三个平台写死。

## 阶段 2：快照与事务

- Btrfs 布局只读探测。
- Arch/Debian/Fedora Snapper core。
- 安装前/结果快照事务 hook。
- 配置备份与 Snapper 恢复入口。
- 可选 grub-btrfs 和 Btrfs Assistant。
- 部分失败事务的保留/修复/回滚语义。

## 阶段 3：Niri + DMS

- Debian 内部模块。
- Niri 独立 session，与 KDE/GNOME 共存。
- DMS、Portal、认证代理、xwayland-satellite 和输入法。
- 配置资产从上游固定来源导入并记录许可证。
- Ubuntu/Fedora 实验性适配。
- 登录、重新登录、卸载恢复和虚拟机测试。

## 阶段 4：SHORiN 外部集成

- 固定 commit 锁定、下载和校验。
- 高级最新版选项。
- Kitty + Fish 与默认 Terminal 的提示。
- 上游自动重启前保存运行记录。
- 重启后第二阶段恢复。
- 外层日志、快照信息和失败处理。

## 阶段 5：扩展能力

- 应用目录：官方仓库、AUR、Flatpak、Homebrew。
- 软件单包重试和失败汇总。
- LazyVim 与应用初始化。
- 虚拟化、Wine、Lutris、Steam、MangoHud。
- 双系统、GRUB 主题、驱动和网络后端专家模块。
- 自更新、修复、重新应用和卸载。

## 近期未决事项

已由实现确定：仓库使用 `OneClickConfiguration`，CLI 为 `oneclick`；Go module 最低语言版本是 1.25，当前 Bubble Tea 固定为 v2.0.9；配置资产随同一个 release 数据目录发布，并由模块清单引用。Homebrew 缺失时下载并校验固定提交的官方安装器，由普通用户执行。Go/依赖升级由单独提交完成，必须通过测试和 TUI 冒烟检查。

仍未确定：

1. 正式视觉标识以及项目名称是否在首个公开 release 前调整。
2. 模块清单和标准结果的最终 schema。
3. 发布签名使用 minisign、cosign 或其他方案。
4. 各平台最低支持版本及支持生命周期。
5. v1 是否把 Linux arm64 与 amd64 同时标为稳定；当前下载锁已覆盖二者。
6. 中文 UI 是否为唯一首发语言，还是同时提供英文。
7. Fedora/Ubuntu Niri + DMS 进入稳定范围的验收条件。
8. Ubuntu Btrfs/Snapper 是否进入后续正式范围。
9. 应用目录首版包含哪些软件分类。

## 下一项建议设计工作

在 Arch、Debian、Ubuntu、Fedora 和 macOS 的可丢弃虚拟机/真机执行完整 apply 验收，重点覆盖包名、Niri 登录、输入法、Snapper 回滚、SHORiN 重启恢复及二次运行幂等性。Vim/Neovim 等扩展能力在核心矩阵通过后再作为独立组件加入。
