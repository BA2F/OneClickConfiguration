#!/bin/sh
set -eu
. "$OCC_DATA_DIR/lib/adapter.sh"

case "$1" in
  probe) test "$OCC_PLATFORM" = macos ;;
  apply)
    occ_result_warning false true false \
      'macOS 不需要 Linux 输入法变量；鼠须管需在系统设置中启用' \
      '打开系统设置 → 键盘 → 输入法，添加鼠须管并重新登录'
    ;;
  verify)
    test -d '/Library/Input Methods/Squirrel.app'
    occ_result success false true false '鼠须管桌面集成前置条件验证通过'
    ;;
  *) exit 64 ;;
esac
