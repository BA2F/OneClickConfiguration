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

- 定稿项目名称、命令名和许可证。
- 建立 Go module、Bubble Tea 最小 TUI 和 release 构建。
- 定稿模块 manifest schema 与标准结果 schema。
- 实现系统探测、计划器、假适配器和 dry-run。
- 实现运行记录、结构化日志、原子状态写入和脱敏。
- 实现配置资产部署器与临时文件系统测试。
- 实现 sudo 一次认证、保活、失效和取消流程。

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

这些内容尚未得到用户确认或需要原型/调研后决定：

1. 项目正式名称、CLI 命令和视觉标识。
2. Go 与 Bubble Tea 的固定版本及升级策略。
3. 模块清单和标准结果的最终 schema。
4. 配置资产是否随主程序发行包一起发布，还是单独版本化下载。
5. 发布签名使用 minisign、cosign 或其他方案。
6. 各平台最低支持版本及支持生命周期。
7. Homebrew 缺失时是否默认引导安装。
8. v1 是否同步支持 Linux arm64。
9. 中文 UI 是否为唯一首发语言，还是同时提供英文。
10. Fedora/Ubuntu Niri + DMS 进入稳定范围的验收条件。
11. Ubuntu Btrfs/Snapper 是否进入后续正式范围。
12. 应用目录首版包含哪些软件分类。

## 下一项建议设计工作

先定稿“模块 manifest + 标准结果 + 命令执行器”的接口，并用一个完全无副作用的示例模块验证计划、日志、取消、重试和 TUI。接口稳定后再开始字体与 Terminal 的真实安装代码。
