#!/bin/sh
set -eu
. "$OCC_DATA_DIR/lib/adapter.sh"

case "$1" in
  probe) command -v pacman >/dev/null ;;
  apply)
    occ_sudo pacman -S --needed --noconfirm terminus-font
    occ_set_system_key /etc/vconsole.conf FONT ter-v24n
    ;;
  verify)
    grep -q '^FONT=ter-v24n$' /etc/vconsole.conf
    ;;
  *) exit 64 ;;
esac
