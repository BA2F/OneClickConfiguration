#!/bin/sh
set -eu
. "$OCC_DATA_DIR/lib/adapter.sh"

case "$1" in
  probe) command -v apt-get >/dev/null ;;
  apply)
    occ_sudo apt-get update
    occ_sudo apt-get install -y fcitx5 fcitx5-rime fcitx5-config-qt fcitx5-frontend-all im-config unzip
    occ_result success true true false 'Fcitx5 与 Rime 已安装；重新登录后加载输入法会话'
    ;;
  verify)
    command -v fcitx5 >/dev/null
    command -v fcitx5-remote >/dev/null
    dpkg-query -W -f='${Status}' fcitx5-rime | grep -q 'install ok installed'
    occ_result success false true false 'Fcitx5 与 Rime 前端验证通过'
    ;;
  *) exit 64 ;;
esac
