#!/bin/sh
set -eu
. "$OCC_DATA_DIR/lib/adapter.sh"

case "$1" in
  probe)
    command -v apt-get >/dev/null
    ;;
  apply)
    occ_sudo apt-get update
    occ_sudo apt-get install -y fontconfig xz-utils fonts-liberation fonts-noto-core fonts-noto-cjk fonts-noto-color-emoji fonts-font-awesome
    occ_install_nerd_font_locked
    occ_deploy_file "$OCC_ASSET_DIR/fonts/fontconfig/default/60-oneclick-fonts.conf" "$OCC_TARGET_HOME/.config/fontconfig/conf.d/60-oneclick-fonts.conf" overlay
    fc-cache -f
    ;;
  verify)
    fc-match sans-serif
    fc-match monospace
    fc-match emoji
    fc-list | grep -qi 'JetBrainsMono Nerd Font'
    test -f "$OCC_TARGET_HOME/.config/fontconfig/conf.d/60-oneclick-fonts.conf"
    ;;
  *) exit 64 ;;
esac
