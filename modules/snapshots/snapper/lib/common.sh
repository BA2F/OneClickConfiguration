#!/bin/sh

occ_snapper_description() {
  stage=$1
  run_id=$(basename "$OCC_RUN_DIR")
  printf 'OneClickConfiguration %s %s\n' "$run_id" "$stage"
}

occ_install_snapper_package() {
  case "$OCC_PLATFORM" in
    arch) occ_sudo pacman -S --needed --noconfirm snapper ;;
    debian) occ_sudo apt-get update; occ_sudo apt-get install -y snapper ;;
    fedora) occ_sudo dnf install -y snapper ;;
    *) return 1 ;;
  esac
}

occ_snapper_has_description() {
  wanted=$1
  occ_sudo snapper -c root list --columns description 2>/dev/null | grep -Fq "$wanted"
}

occ_snapper_create_once() {
  description=$1
  if ! occ_snapper_has_description "$description"; then
    occ_sudo snapper -c root create --type single --cleanup-algorithm number --description "$description"
  fi
}
