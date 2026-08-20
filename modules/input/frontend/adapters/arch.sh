#!/bin/sh
set -eu
. "$OCC_DATA_DIR/lib/adapter.sh"

case "$1" in
  probe) command -v pacman >/dev/null ;;
  apply)
    occ_sudo pacman -S --needed --noconfirm fcitx5 fcitx5-gtk fcitx5-qt fcitx5-rime fcitx5-configtool unzip
    occ_result success true true false 'Fcitx5 与 Rime 已安装；重新登录后加载输入法会话'
    ;;
  verify)
    command -v fcitx5 >/dev/null
    command -v fcitx5-remote >/dev/null
    pacman -Q fcitx5-rime >/dev/null
    occ_result success false true false 'Fcitx5 与 Rime 前端验证通过'
    ;;
  *) exit 64 ;;
esac
