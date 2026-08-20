#!/bin/sh

occ_comment_niri_config_lines() {
  config_file=$1
  temporary_file="$config_file.oneclick"
  awk '
    /^[[:space:]]*\/\// { print; next }
    /spawn-at-startup[[:space:]]+"dms"/ ||
    /xdg-desktop-portal-gnome/ ||
    /spawn-at-startup[[:space:]]+"fcitx5"/ ||
    /spawn-at-startup[[:space:]]+"dsearch"/ ||
    /linuxqq-clipsync/ ||
    /spawn-at-startup[[:space:]]+"xhost"/ {
      match($0, /^[[:space:]]*/)
      indent=substr($0, RSTART, RLENGTH)
      rest=substr($0, RLENGTH + 1)
      print indent "// OneClickConfiguration disabled: " rest
      next
    }
    { print }
  ' "$config_file" > "$temporary_file"
  mv -f "$temporary_file" "$config_file"
}

occ_patch_niri_binds() {
  binds_file=$1
  temporary_file="$binds_file.oneclick"
  sed \
    -e 's#spawn "kitty" "--single-instance" "--class" "quickterminal"#spawn "ghostty" "--class=quickterminal"#g' \
    -e 's#spawn "kitty" "--class" "opencode" "-e" "opencode"#spawn "ghostty" "-e" "opencode"#g' \
    -e 's#spawn "kitty" "--single-instance"#spawn "ghostty"#g' \
    -e 's#spawn "kitty"#spawn "ghostty"#g' \
    "$binds_file" > "$temporary_file"
  mv -f "$temporary_file" "$binds_file"
  temporary_file="$binds_file.oneclick"
  awk '
    /^[[:space:]]*\/\// { print; next }
    /quicksave/ || /quickload/ || /niri-sidebar/ || /shorin-screenrec-menu/ || /bad-apple/ || /random-anime-wallpaper-dms/ {
      match($0, /^[[:space:]]*/)
      indent=substr($0, RSTART, RLENGTH)
      rest=substr($0, RLENGTH + 1)
      print indent "// OneClickConfiguration optional tool unavailable: " rest
      next
    }
    { print }
  ' "$binds_file" > "$temporary_file"
  mv -f "$temporary_file" "$binds_file"
}

occ_prepare_shorin_niri_stage() {
  occ_load_locks
  external_root="$OCC_RUN_DIR/external"
  source_root="$external_root/shorin-dms-niri"
  stage_root="$external_root/shorin-niri-stage"
  mkdir -p "$external_root"
  if [ ! -f "$source_root/dotfiles/.config/niri/config.kdl" ]; then
    archive_file="$external_root/shorin-dms-niri.tar.gz"
    occ_download "$SHORIN_DMS_NIRI_URL" "$SHORIN_DMS_NIRI_SHA256" "$archive_file"
    mkdir -p "$source_root"
    tar -xzf "$archive_file" -C "$source_root" --strip-components=1
  fi
  if [ ! -f "$stage_root/config.kdl" ]; then
    mkdir -p "$stage_root"
    cp -R "$source_root/dotfiles/.config/niri/." "$stage_root/"
    occ_comment_niri_config_lines "$stage_root/config.kdl"
    sed 's#include "dms/colors.kdl"#include optional=true "dms/colors.kdl"#' \
      "$stage_root/config.kdl" > "$stage_root/config.kdl.oneclick"
    mv -f "$stage_root/config.kdl.oneclick" "$stage_root/config.kdl"
    occ_patch_niri_binds "$stage_root/dms/binds.kdl"
  fi
  printf '%s\n' "$stage_root"
}

occ_deploy_niri_dms_config() {
  stage_root=$(occ_prepare_shorin_niri_stage)
  occ_deploy_external_tree "$stage_root" "$OCC_TARGET_HOME/.config/niri" "$OCC_RUN_DIR/external"
  occ_deploy_file "$OCC_ASSET_DIR/desktop/niri-dms/config/outputs.kdl" \
    "$OCC_TARGET_HOME/.config/niri/dms/outputs.kdl" overlay
  occ_deploy_file "$OCC_ASSET_DIR/desktop/niri-dms/systemd/10-niri-env.conf" \
    "$OCC_TARGET_HOME/.config/systemd/user/niri.service.d/10-oneclick-env.conf" overlay
  occ_deploy_file "$OCC_ASSET_DIR/desktop/niri-dms/systemd/10-dms-env.conf" \
    "$OCC_TARGET_HOME/.config/systemd/user/dms.service.d/10-oneclick-env.conf" overlay
  occ_deploy_file "$OCC_ASSET_DIR/desktop/niri-dms/USAGE.zh-CN.md" \
    "$OCC_TARGET_HOME/.config/oneclick/niri-dms/USAGE.zh-CN.md" overlay
  if [ -d "$OCC_TARGET_HOME/.config/niri/scripts" ]; then
    chmod u+x "$OCC_TARGET_HOME/.config/niri/scripts/"* 2>/dev/null || true
  fi

  systemctl --user disable --now dms.service >/dev/null 2>&1 || true
  occ_sudo systemctl --global disable dms.service >/dev/null 2>&1 || true
  systemctl --user add-wants niri.service dms.service
  systemctl --user daemon-reload
}

occ_verify_niri_dms() {
  command -v niri >/dev/null
  command -v dms >/dev/null
  test -f /usr/share/wayland-sessions/niri.desktop || test -f /usr/local/share/wayland-sessions/niri.desktop
  test -f "$OCC_TARGET_HOME/.config/niri/config.kdl"
  test -f "$OCC_TARGET_HOME/.config/niri/dms/binds.kdl"
  test -f "$OCC_TARGET_HOME/.config/systemd/user/niri.service.d/10-oneclick-env.conf"
  test -L "$OCC_TARGET_HOME/.config/systemd/user/niri.service.wants/dms.service"
  test ! -L "$OCC_TARGET_HOME/.config/systemd/user/graphical-session.target.wants/dms.service"
  niri validate
}

occ_install_debian_desktop_utilities() {
  occ_sudo apt-get install -y \
    xdg-desktop-portal-gnome xdg-desktop-portal-gtk \
    wl-clipboard fuzzel grim slurp wf-recorder \
    thunar pavucontrol brightnessctl playerctl cava
}

occ_install_fedora_desktop_utilities() {
  occ_sudo dnf install -y \
    xdg-desktop-portal-gnome xdg-desktop-portal-gtk \
    xwayland-satellite wl-clipboard fuzzel grim slurp wf-recorder \
    thunar pavucontrol brightnessctl playerctl cava
}
