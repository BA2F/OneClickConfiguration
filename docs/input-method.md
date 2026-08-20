# 输入法实现与兼容策略

## 组件边界

输入法不是一个不可拆的安装脚本，而是四层可验证组件：

1. `input.frontend`：Linux 安装 Fcitx5、Rime、GTK/Qt 前端；macOS 安装鼠须管。
2. `input.integration`：按当前桌面和会话部署环境变量、Fcitx5 启动项、默认 profile 和 Chromium 兼容说明。
3. `rime.scheme` 单选组：万象全拼、万象小鹤双拼、雾凇拼音三选一。
4. 平台前端重载与最终校验：校验方案文件、词典目录和语法模型 SHA-256，并把重新登录要求写入运行状态。

方案模块依赖桌面集成，桌面集成再依赖前端，因此计划顺序固定，但每一层仍可单独重试。macOS 的桌面集成不会写入任何 Linux 环境变量。

## 固定来源

| 资产 | 固定版本 | 校验与许可 |
|---|---|---|
| 万象标准版 | `v17.5.4` | SHA-256 写入 `locks/downloads.env`；CC-BY-4.0 |
| 万象 LTS 语法模型 | `wanxiang-lts-zh-hans` LTS | SHA-256 写入锁文件；下载约 401 MiB |
| 雾凇拼音 | `c398c0d4526b012cb3b306f792089abed13e0413` | SHA-256 写入锁文件；GPL-3.0-only |

所有网络文件先完整下载，再核对 SHA-256，校验成功后才进入用户 Rime 目录。不执行上游浮动安装命令，也不使用 `latest` URL。

## 用户数据保护

Linux Rime 根目录是 `~/.local/share/fcitx5/rime`，macOS 是 `~/Library/Rime`。安装器采用增量 overlay，不删除目录中未被本项目列出的文件，因此用户数据库、同步目录和自建词典得以保留。受管文件发生变化时先写入本次运行的 `backups/`；`custom_phrase.txt` 只在缺失时创建。

已有 `~/.config/fcitx5/profile` 不被替换。如果 profile 中没有 Rime，模块返回 `success_with_warnings`，提示用户在 `fcitx5-configtool` 中添加；全新 profile 则默认包含键盘和 Rime。

## 会话变量

变量同时部署到 `~/.config/environment.d/90-oneclick-input-method.conf`，并由 `.profile` 中的受管理区块加载，以兼容不同显示管理器。策略如下：

| 会话 | 变量策略 | 启动策略 |
|---|---|---|
| X11 | 设置 XIM、GTK、Qt、SDL 为 Fcitx | XDG Autostart |
| KDE Wayland | 只设置 `XMODIFIERS` 和 Qt 6 fallback；不全局设置 `GTK_IM_MODULE`/`QT_IM_MODULE` | 用户在“系统设置 → 虚拟键盘”选择 Fcitx5 |
| GNOME Wayland | 设置 `XMODIFIERS`、Qt fallback，不全局强制 GTK | XDG Autostart |
| niri/其他 Wayland | 设置 XIM、GTK、Qt、SDL fallback | XDG Autostart；后续在 niri 模块中做专项验证 |

KDE 的虚拟键盘选择不能靠伪造配置文件安全完成，因此模块明确返回警告和重新登录状态，而不声称完全自动化。

## Chrome、Chromium 与 Electron

Fcitx 官方说明显示，XWayland 和原生 Wayland 所需路径不同，而且 KWin 与支持 text-input-v3 的合成器参数也不同。因此项目不会全局改写 `.desktop` 文件。它部署一份兼容说明到：

```text
~/.config/oneclick/input-method/chromium-compatibility.txt
```

默认优先浏览器发行版的启动方式；XWayland 故障时按应用设置 `GTK_IM_MODULE=fcitx`。原生 Wayland 可测试 Ozone 与 `--enable-wayland-ime`，KWin 使用 text-input-v1，明确支持 v3 的合成器才使用 text-input-v3。每次浏览器大版本升级后应重新验证这些建议。
