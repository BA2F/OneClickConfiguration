#!/bin/sh
set -eu
. "$OCC_DATA_DIR/lib/adapter.sh"

case "$1" in
  probe) occ_brew_path >/dev/null || { printf 'Homebrew is required for Squirrel installation\n' >&2; exit 1; } ;;
  apply)
    occ_brew install --cask squirrel
    occ_result success true true false '鼠须管已安装；请重新登录并在系统设置的输入法中启用鼠须管'
    ;;
  verify)
    occ_brew list --cask squirrel >/dev/null
    test -d '/Library/Input Methods/Squirrel.app'
    occ_result success false true false '鼠须管验证通过；需在系统设置中启用'
    ;;
  *) exit 64 ;;
esac
