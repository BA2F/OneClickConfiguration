# 配置资产管理

## 原则

`.zshrc` 片段、Ghostty、Starship、Vim、Fontconfig、Fcitx5 和 Rime 等个性化内容作为配置资产独立存放。修改外观或默认行为时优先只改资产，不修改平台安装逻辑。

模块通过资产 ID 引用配置，不把大段配置内嵌进 Shell 或 Go 源码。

## 建议结构

```text
assets/
├── terminal/
│   ├── zsh/default/
│   ├── ghostty/default/
│   └── starship/default/
├── editor/
│   ├── vim/minimal/
│   ├── vim/shorin-style/
│   ├── neovim/minimal/
│   └── lazyvim/overlays/
├── fonts/
│   └── fontconfig/default/
└── input-method/
    ├── fcitx5/
    ├── squirrel/
    └── rime/
        ├── wanxiang-full/
        ├── ice-grammar/
        └── wanxiang-flypy/
```

每个第三方资产或派生配置必须记录来源、固定版本/提交、许可证、修改说明和校验值。

## 部署模式

每项资产必须声明一种模式：

| 模式 | 行为 | 适用场景 |
|---|---|---|
| `create-if-missing` | 仅目标不存在时创建 | 不希望接管的用户文件 |
| `managed-include` | 在用户入口加入一次受管理引用 | `.zshrc` 等可组合配置 |
| `managed-block` | 只维护明确标记的一段 | 环境变量、应用参数 |
| `overlay` | 只部署项目拥有的文件 | 多文件应用配置 |
| `replace-with-backup` | 备份后完整替换 | 用户明确选择接管的配置 |
| `ask-on-conflict` | 检测已有内容后交给用户选择 | 无可靠合并机制的程序 |

部署器不得用无条件 `cp -rf` 覆盖整个用户配置目录。

## 变更与所有权记录

每个被管理文件记录：

- 资产 ID 与项目版本。
- 目标路径和目标用户。
- 部署模式。
- 部署前、部署后哈希。
- 原文件备份位置。
- 创建、修改、合并或保持不变。
- 用户是否在部署后产生漂移。

更新时：

- 目标仍等于上次项目版本时，可安全升级。
- 目标被用户修改时，展示差异并选择保留、合并、备份替换或跳过。
- 无法证明所有权时，不自动删除。

## 默认 Terminal 资产

默认 Terminal 是：

```text
Zsh + Ghostty + Starship
```

推荐让用户 `.zshrc` 只包含一个受管理引用，实际别名、插件初始化和 Starship 初始化放入项目资产目录。Ghostty 和 Starship 是否支持安全 include、应采用 overlay 还是备份替换，需要在对应版本验证后记录，不能预先假定。

首个实现已经确定以下路径和部署模式：

- `.zshrc` 使用 `managed-block`，仅维护 `OneClickConfiguration:terminal.zsh-ghostty-starship` 标记区块，区块加载 `~/.config/oneclick/zsh/init.zsh`。
- Zsh 实际外观/行为资产使用 `overlay` 部署到 `~/.config/oneclick/zsh/init.zsh`。
- Starship 使用 `overlay` 部署到 `~/.config/starship.toml`。
- Linux Ghostty 使用当前默认文件名 `~/.config/ghostty/config.ghostty`。
- macOS Ghostty 使用 `~/Library/Application Support/com.mitchellh.ghostty/config.ghostty`。

Go 配置部署器只允许从发行包 `assets/` 读取，并只允许写入已解析的目标用户家目录。写入前会解析符号链接，拒绝通过 `~/.config` 等链接逃逸到家目录之外；现有文件变更前进入本次运行的 `backups/`，哈希和动作追加到 `changes/manifest.json`。重复部署相同内容返回 `unchanged`，不会重复追加 `.zshrc` 区块。

资产必须使用已安装并验证过的字体名称。默认终端字体为 JetBrains Mono Nerd Font；如果用户保留原 Ghostty 配置，则不强制改字体。

## 字体资产

Linux Fontconfig 默认回退意图：

```text
sans-serif → Noto Sans → Noto Sans CJK SC → Noto Color Emoji
serif      → Noto Serif → Noto Serif CJK SC → Noto Color Emoji
monospace  → JetBrainsMono Nerd Font → Noto Sans Mono CJK SC → Noto Color Emoji
```

Font Awesome 不作为普通文本的全局回退，以避免私用区码位冲突。TTY Terminus 是系统配置，不用于完整中文显示。

## 编辑器资产

TUI 提供：保持当前、Vim 基础版、Vim SHORiN 风格、Neovim 基础版、LazyVim和不安装。

- 保持当前为已有编辑器时的默认选择。
- 完全没有可用编辑器时建议最小 Vim。
- LazyVim 始终可选，不属于默认 Terminal。
- Fcitx5 插入模式切换只在 Linux + Fcitx5 环境启用。
- macOS 鼠须管使用平台独立适配，不复制 `fcitx5-remote` 配置。
- SHORiN 风格中改变 `y/x/p` 系统剪贴板行为的映射必须明确标注，不能作为唯一默认。

## 输入法资产

- Linux 配置根是 Fcitx5 + Rime；macOS 是鼠须管 + Rime。
- 输入方案、语法模型、平台外观和用户词典分别管理。
- 用户词典默认只备份或保留，不能随静态资产覆盖。
- Chrome/Chromium/Electron 参数属于兼容策略，不写入 Rime 资产。
- 会话变量属于桌面集成，不写入 `.zshrc`。
- Fcitx5 profile 使用 `create-if-missing`：全新系统默认加入 Rime，已有 profile 保留；若其中没有 Rime，运行结果给出警告而不是覆盖用户输入法组。
- Rime 上游文件按文件 overlay 并逐个备份，不清空配置根；`*.userdb`、同步目录和其他未受管文件不会被删除。
- `custom_phrase.txt` 使用 `create-if-missing`，避免升级时覆盖用户固定词条。
- 约 401 MiB 的语法模型使用流式文件安装与 SHA-256 验证，避免通用资产部署器一次把新旧模型全部读入内存。

## 卸载与重新应用

`reapply` 只重新部署用户选择的资产；`uninstall` 只移除能够证明由项目创建的文件或受管理片段，并优先恢复原备份。项目不会因为某个包曾由自己安装，就在卸载配置时自动删除可能已被其他用途依赖的系统包。
