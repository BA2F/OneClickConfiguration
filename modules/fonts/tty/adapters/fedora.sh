#!/bin/sh
set -eu
. "$OCC_DATA_DIR/lib/adapter.sh"

case "$1" in
  probe) command -v dnf >/dev/null ;;
  apply)
    occ_sudo dnf install -y terminus-fonts-console
    occ_set_system_key /etc/vconsole.conf FONT ter-v24n
    ;;
  verify)
    grep -q '^FONT=ter-v24n$' /etc/vconsole.conf
    ;;
  *) exit 64 ;;
esac
