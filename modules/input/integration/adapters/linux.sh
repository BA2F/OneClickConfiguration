#!/bin/sh
set -eu
. "$OCC_DATA_DIR/lib/adapter.sh"
. "$OCC_DATA_DIR/modules/input/lib/integration.sh"

case "$1" in
  probe)
    test "$OCC_PLATFORM" != macos
    ;;
  apply)
    occ_deploy_input_integration
    ;;
  verify)
    occ_verify_input_integration
    occ_result success false true false '输入法桌面集成验证通过；重新登录后生效'
    ;;
  *) exit 64 ;;
esac
