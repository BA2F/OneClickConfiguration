#!/bin/sh
set -eu

case "$1" in
  probe)
    command -v brew >/dev/null || { printf 'Homebrew is required for macOS font installation\n' >&2; exit 1; }
    ;;
  apply)
    brew install --cask font-jetbrains-mono-nerd-font font-fontawesome
    ;;
  verify)
    brew list --cask font-jetbrains-mono-nerd-font >/dev/null
    brew list --cask font-fontawesome >/dev/null
    ;;
  *) exit 64 ;;
esac
