# 镜像与快照设计

## Asia/Shanghai 镜像流程

系统检测在完整模块选择前完成。检测到 `Asia/Shanghai` 时默认进入镜像候选测速；其他时区仍允许用户主动测速。时区只是触发条件，不直接决定最终镜像。

流程：

```text
识别当前源和发行版版本
→ 生成可信候选源
→ HTTPS 连接/首包/有限下载测试
→ 显示结果并允许保持当前源
→ 备份源配置
→ 应用选择
→ 刷新索引并验证签名
→ 失败时恢复原源
```

约束：

- 不只使用 ping 判断速度和可用性。
- 每个候选源单独超时，一个失败不终止测速。
- 不关闭 GPG 或仓库签名检查。
- 不覆盖用户自定义源而不备份。
- Arch 官方仓库与 archlinuxcn 分开管理。
- Debian/Ubuntu 必须识别版本代号、组件和 source 格式。
- Fedora 与 Homebrew 使用各自适配器。
- 镜像选择、测速结果和恢复文件进入运行记录。

当前实现为 `system.mirrors` 默认组件，并由字体、Terminal、输入法前端等包安装组件依赖，确保它先执行：

- Arch：备份 `mirrorlist`，Reflector 仅测试中国 HTTPS 镜像；刷新失败恢复原文件并以警告继续。
- Debian/Ubuntu：对官方、清华和中科大 `InRelease` 做有限下载测速，只替换 sources 中可识别的官方 URI；`apt-get update` 失败立即恢复全部备份。
- Fedora：保留官方 metalink 和签名策略，只在 `dnf.conf` 启用 `fastestmirror` 与并行下载。
- macOS：默认不持久写入第三方 Homebrew 镜像变量。

非 `Asia/Shanghai` 时区只验证包管理器，保持当前源。

## Btrfs 前置探测

Snapper 模块只在探测确认后可选：

- 根文件系统是否为 Btrfs。
- `/`、`/home`、`/var`、`/boot` 的实际挂载与子卷。
- 是否已经存在 Snapper 配置和快照。
- 默认子卷和挂载选项是否与回滚方式兼容。
- EFI 与 `/boot` 是否在 Btrfs 之外。
- 是否有足够空间创建快照。
- 是否存在加密、双系统或自定义引导限制。

本项目不在已安装系统上自动重分区或重建子卷布局。如果布局不满足条件，TUI 解释原因并跳过，而不是尝试“修复”磁盘结构。

## Snapper 模块拆分

```text
snapshots.snapper-core
├── 安装与创建配置
├── 清理策略和定时器
└── 快照验证

snapshots.transaction-hooks
├── 执行计划前置快照
└── 成功/降级结果快照

snapshots.boot-integration
├── grub-btrfs
├── 快照启动项
└── 引导配置验证

snapshots.ui
└── Btrfs Assistant 等可选工具
```

当前已实现 `snapshots.snapper` root 事务组件。它是显式可选项，不会因检测到 Btrfs 就自动修改文件系统。执行器支持模块 `finalize` 阶段：Snapper 在其他组件之前创建 `pre`，整次运行结束后根据全局结果创建 `post-success` 或 `post-partial`。如果 `/.snapshots` 已存在但 root 配置缺失，组件拒绝删除或接管该目录并保留现场。

Snapper 核心、GRUB 集成和图形工具不能被当作一个不可分割安装步骤。

## 事务边界

- 用户级 Terminal/Rime 资产：文件备份，不要求系统快照。
- 系统包批量安装：一个 pre 快照，完成验证后创建结果快照。
- Niri、DMS 和显示管理器：独立事务。
- GRUB、驱动和网络：各自独立高风险事务。
- SHORiN：由上游控制内部快照；本项目只记录外层状态和已知快照信息。

“安装前/安装后快照”不是简单在所有脚本前后各调用一次。只有最终状态经过验证后才标记成功结果快照；部分失败必须带清晰描述。

## 回滚入口

TUI 至少区分：

- 恢复单个配置资产。
- 恢复一次运行的所有用户配置备份。
- Snapper 选择快照并显示差异。
- 通过当前系统执行 Snapper 回滚。
- 通过 GRUB 快照启动后完成恢复。

回滚前再次说明不会自动恢复的路径。回滚本身是高风险动作，需要新的运行记录和日志。

## 平台范围

- Arch：目标支持 Snapper、事务快照、Btrfs Assistant 和可选 GRUB 集成。
- Debian：Btrfs 布局检测通过后目标支持。
- Fedora：Btrfs 布局检测通过后目标支持，需专项验证默认布局。
- Ubuntu：v1 不默认提供，未来按真实 Btrfs 场景扩展。
- macOS：不适用；不把 APFS 快照纳入 v1。
