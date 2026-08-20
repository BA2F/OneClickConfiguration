# 第三方软件与配置说明

除非文件另有声明，OneClickConfiguration 自有的源代码、Shell 适配器、文档和配置资产使用 GNU Affero General Public License v3.0 or later（AGPL-3.0-or-later）。

本项目会调用系统包管理器，或在用户选择对应模块时下载、安装、转换第三方软件和配置。第三方内容不因本项目的许可证而改变，其版权和许可证仍属于各自作者。

主要外部项目包括但不限于：

- SHORiN Arch Setup：AGPL-3.0-or-later；作为独立外部安装器运行。
- Niri：GPL-3.0-or-later；按固定 release 下载源码或使用平台软件包。
- Bubble Tea：MIT；作为 Go module 依赖链接，不复制其仓库源码。
- Rime Ice：GPL-3.0-only；由输入法模块按固定提交下载。
- 万象拼音：CC-BY-4.0；由输入法模块按固定 release 下载。
- 万象语法模型：遵循其上游发布条款，由用户选择后下载。
- Ghostty、Starship、Nerd Fonts、Font Awesome、Homebrew、Fcitx5、Rime/Squirrel、DMS 和各发行版软件包：遵循各自许可证和软件源条款。

`shorin-dms-niri`、`debian-niri-setup`、`lewislulu/terminal-setup` 等未在仓库根目录提供可识别许可证的上游，仅用于研究、运行时来源或独立重写参考；本仓库不主张获得其未明确授予的再分发权。详细来源、固定版本和当前处理方式见 [`research/SOURCES.md`](research/SOURCES.md)。

发布前如新增复制或修改的第三方文件，维护者必须保留其版权声明、许可证和修改说明；若许可证与 AGPL-3.0-or-later 不兼容，不得并入本项目发布包。
