#!/bin/sh
set -eu
. "$OCC_DATA_DIR/lib/adapter.sh"

case "$1" in
  probe)
    command -v pacman >/dev/null
    ;;
  apply)
    occ_sudo pacman -S --needed --noconfirm fontconfig noto-fonts noto-fonts-cjk noto-fonts-emoji ttf-liberation ttf-jetbrains-mono-nerd ttf-font-awesome
    occ_deploy_file "$OCC_ASSET_DIR/fonts/fontconfig/default/60-oneclick-fonts.conf" "$OCC_TARGET_HOME/.config/fontconfig/conf.d/60-oneclick-fonts.conf" overlay
    fc-cache -f
    ;;
  verify)
    fc-match sans-serif
    fc-match monospace
    fc-match emoji
    test -f "$OCC_TARGET_HOME/.config/fontconfig/conf.d/60-oneclick-fonts.conf"
    ;;
  *) exit 64 ;;
esac
