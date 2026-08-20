#!/bin/sh
set -eu
. "$OCC_DATA_DIR/lib/adapter.sh"

case "$1" in
  probe)
    occ_brew_path >/dev/null || { printf 'Homebrew is required for macOS font installation\n' >&2; exit 1; }
    ;;
  apply)
    occ_brew install --cask font-jetbrains-mono-nerd-font font-fontawesome
    ;;
  verify)
    occ_brew list --cask font-jetbrains-mono-nerd-font >/dev/null
    occ_brew list --cask font-fontawesome >/dev/null
    ;;
  *) exit 64 ;;
esac
