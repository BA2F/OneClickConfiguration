# OneClickConfiguration

面向 Arch Linux、Debian、Ubuntu、Fedora 和 macOS 的新系统初始化与桌面配置工具。目前处于架构设计阶段，尚未提供可执行安装器。

项目目标是通过美观的 TUI 生成可审查的执行计划，让用户自行勾选字体、终端、输入法、快照、桌面环境和应用配置；执行过程必须支持日志、配置备份、错误隔离、断点续跑、单模块重试和脱敏 AI 诊断包。

## 已接受的核心决策

- 使用极小的 POSIX Shell 引导脚本下载并校验发行包。
- 使用预编译的 Go + Bubble Tea 主程序提供 TUI、规划、状态、日志和恢复能力；目标机器不需要安装 Go。
- 系统能力由统一模块提供，发行版差异放入平台适配器，个性化配置作为独立配置资产维护。
- 默认终端方案是 Zsh + Ghostty + Starship；Arch 用户可额外选择由 SHORiN 配置的 Kitty + Fish。
- Linux 使用 Fcitx5 + Rime，macOS 使用鼠须管；默认方案是万象全拼标准版 + 万象语法模型。
- 需要提权时使用 sudo 自身的短期凭据缓存，不保存密码，也不创建临时 `NOPASSWD: ALL` 规则。
- SHORiN Arch 一键配置默认运行验证过的固定提交，高级选项才允许跟随上游最新版。

## 文档导航

- [项目术语](./CONTEXT.md)
- [总体架构](./docs/architecture.md)
- [模块规范](./docs/module-specification.md)
- [平台与功能矩阵](./docs/platform-matrix.md)
- [TUI 与用户流程](./docs/tui-ux.md)
- [配置资产管理](./docs/configuration-assets.md)
- [镜像与快照设计](./docs/mirrors-and-snapshots.md)
- [Niri + DMS 桌面设计](./docs/niri-dms.md)
- [SHORiN 借鉴与集成](./docs/shorin-integration.md)
- [错误、恢复与诊断](./docs/error-recovery.md)
- [权限与供应链安全](./docs/security-and-privilege.md)
- [测试策略](./docs/testing-strategy.md)
- [实施路线图与未决事项](./docs/roadmap.md)
- [上游调研来源](./research/SOURCES.md)
- [架构决策记录](./docs/adr/)

## 当前范围

当前工作只确认架构、模块接口和平台策略。所有平台支持状态、最低版本、包名映射及外部资源校验值，都必须在实现和虚拟机验证后才能标记为稳定。
