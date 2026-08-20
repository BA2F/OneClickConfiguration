# OneClickConfiguration

面向 Arch Linux、Debian、Ubuntu、Fedora 和 macOS 的新系统初始化与桌面配置工具。目前是可运行的开发版：Go/Bubble Tea 编排器、TUI、执行计划、错误隔离、恢复入口，以及镜像、Snapper 事务、字体、默认 Terminal、跨平台 Rime 输入法、Niri + DMS、SHORiN 外部组件和校验发行引导已经落地；跨平台实机验收仍在进行。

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
- [输入法实现与兼容策略](./docs/input-method.md)
- [镜像与快照设计](./docs/mirrors-and-snapshots.md)
- [Niri + DMS 桌面设计](./docs/niri-dms.md)
- [SHORiN 借鉴与集成](./docs/shorin-integration.md)
- [错误、恢复与诊断](./docs/error-recovery.md)
- [权限与供应链安全](./docs/security-and-privilege.md)
- [测试策略](./docs/testing-strategy.md)
- [构建、发布与引导](./docs/release.md)
- [实施路线图与未决事项](./docs/roadmap.md)
- [上游调研来源](./research/SOURCES.md)
- [架构决策记录](./docs/adr/)

## 一键启动

```sh
git clone https://github.com/BA2F/OneClickConfiguration.git
cd OneClickConfiguration
chmod +x bootstrap.sh
./bootstrap.sh
```

发布版引导会按系统和架构下载预编译包、校验 `checksums.txt`，再从用户数据目录运行，因此目标机器不需要 Go。源码工作区已有 `dist/` 时会优先使用本地发布包；也可用 `OCC_VERSION` 固定 GitHub Release，或用 `OCC_RELEASE_BASE_URL` 指向提供相同校验文件的镜像。

## 开发运行

从源码开发需要 Go 1.25 或更新版本；正式使用预编译程序，目标机器无需 Go。

```sh
go run ./cmd/oneclick --list
go run ./cmd/oneclick --select default --plan
go run ./cmd/oneclick --select default --dry-run
go run ./cmd/oneclick
```

`--apply` 和 TUI 的执行确认会安装软件并修改配置；在虚拟机和测试机验证完成前不要在重要生产环境使用。恢复命令：

```sh
oneclick retry "/path/to/run" <module-id> [--dry-run]
oneclick resume "/path/to/run" [--dry-run]
oneclick diagnose "/path/to/run"
oneclick bundle "/path/to/run" [output.tar.gz]
```

## 当前范围

当前代码已经能生成真实跨平台计划并执行基础组件，但“目标稳定”仍是设计目标。所有平台支持状态、最低版本、包名映射及外部资源校验值，都必须经过对应发行版虚拟机或真机验证后才能正式标记稳定。
