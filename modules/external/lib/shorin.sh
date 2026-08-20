#!/bin/sh

occ_prepare_shorin_wrapper() {
  wrapper_dir="$OCC_RUN_DIR/external/wrappers"
  mkdir -p "$wrapper_dir"
  install -m 0755 "$OCC_ASSET_DIR/external/shorin/wrappers/systemctl" "$wrapper_dir/systemctl"
  printf '%s\n' "$wrapper_dir"
}

occ_run_shorin_source() {
  source_dir=$1
  test -f "$source_dir/install.sh"
  wrapper_dir=$(occ_prepare_shorin_wrapper)
  printf 'SHORiN source: %s\n' "$source_dir"
  printf 'Automatic reboot is deferred by PATH wrapper: %s\n' "$wrapper_dir/systemctl"
  occ_sudo env "PATH=$wrapper_dir:/usr/local/sbin:/usr/local/bin:/usr/bin:/usr/sbin:/bin:/sbin" bash "$source_dir/install.sh"
}
