# 构建、发布与引导

## 发行结构

发布流程生成四个关闭 CGO 的自包含压缩包：

- `oneclick-linux-amd64.tar.gz`
- `oneclick-linux-arm64.tar.gz`
- `oneclick-macos-amd64.tar.gz`
- `oneclick-macos-arm64.tar.gz`
- `checksums.txt`

每个压缩包包含 `bin/oneclick`、`modules/`、`assets/`、`lib/`、`locks/`、`README.md`、`LICENSE`、`THIRD_PARTY_NOTICES.md` 和 `VERSION`。Go 只用于构建，目标机器不需要 Go 运行时或系统动态库。

本地构建：

```sh
./scripts/check.sh
./scripts/build-release.sh v0.1.0
```

构建脚本拒绝覆盖已有同名产物。GitHub Actions 在 `v*` tag 上先执行检查，再构建四个平台并把压缩包与校验文件上传到 Release。

## 引导信任链

`bootstrap.sh` 按以下顺序选择运行来源：

1. 工作区 `bin/oneclick-<os>-<arch>`；
2. 工作区 `dist/` 中已构建并带校验文件的发布包；
3. 开发工作区且本机有 Go 时临时编译；
4. 指定镜像、指定 GitHub Release 或 GitHub 最新 Release。

公开测试阶段，源码仓库的 `PREVIEW_VERSION` 指向当前预发布标签，因此 clone 后直接运行也会取得预发布包。显式设置 `OCC_VERSION` 的优先级更高；正式版发布时可以移除预览指针，让默认路径回到 GitHub 最新正式 Release。

下载路径先取得 `checksums.txt` 和单个平台压缩包，验证 SHA-256 后才解压。不会使用 `curl | sh`，也不会以 root 运行编排器。可复现部署使用：

```sh
OCC_VERSION=v0.1.0 ./bootstrap.sh
```

受控镜像或离线文件目录使用：

```sh
OCC_RELEASE_BASE_URL=https://mirror.example/oneclick/v0.1.0 ./bootstrap.sh
```

镜像必须同时提供原样 `checksums.txt`。首次公开稳定版前还应在 SHA-256 之外确定 minisign、cosign 或等价发布签名方案。

## 安装与恢复位置

校验后的包安装到 `${XDG_DATA_HOME:-$HOME/.local/share}/oneclickconfiguration/releases/<version>-<os>-<arch>`。引导会显示恢复程序绝对路径；即使某个安装模块失败，仍可直接运行该程序的 `retry`、`resume`、`diagnose` 与 `bundle` 子命令。

临时下载在退出时删除。运行日志、备份、诊断报告和已安装的版本化程序是产品数据，不视为构建缓存；清理旧版本时必须先确认没有恢复任务依赖它。
