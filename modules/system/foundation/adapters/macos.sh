#!/bin/sh
set -eu
. "$OCC_DATA_DIR/lib/adapter.sh"

case "$1" in
  probe)
    command -v curl >/dev/null
    command -v bash >/dev/null
    ;;
  apply)
    if occ_brew_path >/dev/null 2>&1; then
      occ_result success false false false 'Homebrew 已存在'
      exit 0
    fi
    occ_load_locks
    temp_dir=$(occ_temp_dir)
    trap 'occ_remove_temp_dir "$temp_dir"' 0 1 2 15
    occ_download "$HOMEBREW_INSTALL_URL" "$HOMEBREW_INSTALL_SHA256" "$temp_dir/homebrew-install.sh"
    NONINTERACTIVE=1 /bin/bash "$temp_dir/homebrew-install.sh"
    occ_brew_path >/dev/null
    occ_remove_temp_dir "$temp_dir"
    trap - 0 1 2 15
    occ_result success true false false "Homebrew 官方安装脚本固定提交 $HOMEBREW_INSTALL_COMMIT 已执行"
    ;;
  verify)
    brew_binary=$(occ_brew_path)
    "$brew_binary" --version
    occ_result success false false false "Homebrew 验证通过：$brew_binary"
    ;;
  *) exit 64 ;;
esac
