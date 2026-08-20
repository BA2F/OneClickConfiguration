#!/bin/sh
set -eu
. "$OCC_DATA_DIR/lib/adapter.sh"

occ_platform_package_manager() {
  case "$OCC_PLATFORM" in
    arch) printf '%s\n' pacman ;;
    debian|ubuntu) printf '%s\n' apt-get ;;
    fedora) printf '%s\n' dnf ;;
    *) return 1 ;;
  esac
}

case "$1" in
  probe) manager=$(occ_platform_package_manager); command -v "$manager" >/dev/null ;;
  apply) manager=$(occ_platform_package_manager); occ_result success false false false "系统包管理器已存在：$manager" ;;
  verify) manager=$(occ_platform_package_manager); command -v "$manager" >/dev/null; occ_result success false false false "系统包管理器验证通过：$manager" ;;
  *) exit 64 ;;
esac
