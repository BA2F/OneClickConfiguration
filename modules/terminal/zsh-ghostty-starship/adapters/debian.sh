#!/bin/sh
set -eu
. "$OCC_DATA_DIR/lib/adapter.sh"
. "$OCC_DATA_DIR/modules/terminal/zsh-ghostty-starship/lib/config.sh"

case "$1" in
  probe) command -v apt-get >/dev/null ;;
  apply)
    occ_sudo apt-get update
    occ_sudo apt-get install -y ca-certificates curl zsh zsh-autosuggestions zsh-syntax-highlighting xz-utils
    if apt-cache show starship >/dev/null 2>&1; then
      occ_sudo apt-get install -y starship
    elif ! command -v starship >/dev/null 2>&1; then
      occ_install_starship_locked
    fi
    if ! command -v ghostty >/dev/null 2>&1; then
      if apt-cache show ghostty >/dev/null 2>&1; then
        occ_sudo apt-get install -y ghostty
      else
        occ_install_ghostty_deb_locked
      fi
    fi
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
