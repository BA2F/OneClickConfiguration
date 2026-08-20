#!/bin/sh
set -eu
. "$OCC_DATA_DIR/lib/adapter.sh"
. "$OCC_DATA_DIR/modules/terminal/zsh-ghostty-starship/lib/config.sh"

case "$1" in
  probe) command -v pacman >/dev/null ;;
  apply)
    occ_sudo pacman -S --needed --noconfirm zsh ghostty starship zsh-autosuggestions zsh-syntax-highlighting zsh-completions
    occ_set_linux_zsh_default
    occ_deploy_terminal_config
    ;;
  verify)
    command -v zsh >/dev/null
    command -v ghostty >/dev/null
    command -v starship >/dev/null
    occ_verify_terminal_config
    ;;
  *) exit 64 ;;
esac
