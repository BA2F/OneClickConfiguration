#!/bin/sh
set -eu
. "$OCC_DATA_DIR/lib/adapter.sh"

case "$1" in
  probe) command -v apt-get >/dev/null ;;
  apply)
    occ_sudo env DEBIAN_FRONTEND=noninteractive apt-get install -y console-setup console-terminus
    occ_set_system_key /etc/default/console-setup CHARMAP '"UTF-8"'
    occ_set_system_key /etc/default/console-setup FONTFACE '"Terminus"'
    occ_set_system_key /etc/default/console-setup FONTSIZE '"12x24"'
    ;;
  verify)
    grep -q '^FONTFACE="Terminus"$' /etc/default/console-setup
    grep -q '^FONTSIZE="12x24"$' /etc/default/console-setup
    ;;
  *) exit 64 ;;
esac
