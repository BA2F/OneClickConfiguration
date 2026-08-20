---
status: accepted
---

# 使用 Go 和 Bubble Tea 构建主执行器

项目采用极小的 POSIX Shell 引导脚本和预编译的 Go + Bubble Tea 主程序。纯 Shell + fzf 难以可靠承载跨平台依赖规划、断点续跑和结构化错误状态；Rust + Ratatui 同样可行，但会增加当前场景下没有明显回报的实现与交叉编译复杂度。目标机器只下载编译好的程序，不需要安装 Go。

## Consequences

平台操作仍保留在声明文件和少量可审查的 Shell 适配器中。发布流程必须构建并校验 Linux/macOS 的 amd64 与 arm64 产物，主程序版本与模块/资产版本必须一起记录。
