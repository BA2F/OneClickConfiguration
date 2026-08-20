#!/bin/sh
set -eu
. "$OCC_DATA_DIR/lib/adapter.sh"

case "$1" in
  probe)
    command -v dnf >/dev/null
    ;;
  apply)
    occ_sudo dnf install -y fontconfig xz liberation-fonts google-noto-sans-fonts google-noto-serif-fonts google-noto-cjk-fonts google-noto-color-emoji-fonts jetbrains-mono-fonts-all fontawesome-fonts-all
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
