#!/bin/sh
set -eu
. "$OCC_DATA_DIR/lib/adapter.sh"
. "$OCC_DATA_DIR/modules/input/lib/rime.sh"

case "$1" in
  probe)
    command -v curl >/dev/null
    command -v unzip >/dev/null
    occ_require_free_kib 1048576
    ;;
  apply)
    occ_install_wanxiang "$OCC_ASSET_DIR/input-method/rime/wanxiang-flypy/wanxiang.custom.yaml"
    occ_reload_rime
    occ_result success true true false '万象小鹤双拼与万象语法模型已安装；用户词库未被清理'
    ;;
  verify)
    occ_verify_wanxiang '/base/小鹤双拼'
    occ_result success false true false '万象小鹤双拼与语法模型校验通过'
    ;;
  *) exit 64 ;;
esac
