#!/bin/sh

occ_prepare_debian_niri_upstream() {
  occ_load_locks
  external_root="$OCC_RUN_DIR/external"
  setup_root="$external_root/debian-niri-setup"
  niri_root="$external_root/niri-$NIRI_VERSION"
  mkdir -p "$external_root"
  if [ ! -f "$setup_root/01-install-niri.sh" ]; then
    setup_archive="$external_root/debian-niri-setup.tar.gz"
    occ_download "$DEBIAN_NIRI_SETUP_URL" "$DEBIAN_NIRI_SETUP_SHA256" "$setup_archive"
    mkdir -p "$setup_root"
    tar -xzf "$setup_archive" -C "$setup_root" --strip-components=1
  fi
  if [ ! -f "$niri_root/Cargo.toml" ]; then
    niri_archive="$external_root/niri-$NIRI_VERSION.tar.gz"
    occ_download "$NIRI_SOURCE_URL" "$NIRI_SOURCE_SHA256" "$niri_archive"
    mkdir -p "$niri_root"
    tar -xzf "$niri_archive" -C "$niri_root" --strip-components=1
    # The pinned source is complete; this marker prevents the reference installer
    # from replacing it with a floating clone. Its best-effort git pull then no-ops.
    mkdir -p "$niri_root/.git"
  fi
  printf '%s\n%s\n' "$setup_root" "$niri_root"
}
