#!/bin/sh
set -eu
. "$OCC_DATA_DIR/lib/adapter.sh"
. "$OCC_DATA_DIR/modules/terminal/zsh-ghostty-starship/lib/config.sh"

case "$1" in
  probe)
    occ_brew_path >/dev/null || { printf 'Homebrew is required for macOS terminal installation\n' >&2; exit 1; }
    ;;
  apply)
    occ_brew install starship zsh-autosuggestions zsh-syntax-highlighting zsh-completions
    occ_brew install --cask ghostty
    if [ "${SHELL:-}" != /bin/zsh ]; then
      occ_sudo chsh -s /bin/zsh "$OCC_TARGET_USER"
    fi
    occ_deploy_terminal_config
    ;;
  verify)
    command -v zsh >/dev/null
    occ_brew list starship >/dev/null
    test -d /Applications/Ghostty.app
    occ_verify_terminal_config
    ;;
  *) exit 64 ;;
esac
