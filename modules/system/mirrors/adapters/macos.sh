#!/bin/sh
set -eu
. "$OCC_DATA_DIR/lib/adapter.sh"

case "$1" in
  probe) occ_brew_path >/dev/null ;;
  apply) occ_result success false false false 'macOS 保持 Homebrew 当前源；不自动写入第三方镜像环境变量' ;;
  verify) occ_brew config >/dev/null; occ_result success false false false 'Homebrew 配置可读取' ;;
  *) exit 64 ;;
esac
