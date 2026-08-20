#!/bin/sh

occ_input_environment_name() {
  desktop=$(printf '%s' "$OCC_DESKTOP" | tr '[:upper:]' '[:lower:]')
  session=$(printf '%s' "$OCC_SESSION_TYPE" | tr '[:upper:]' '[:lower:]')
  if [ "$session" != wayland ]; then
    printf '%s\n' x11
  elif printf '%s' "$desktop" | grep -Eq 'kde|plasma'; then
    printf '%s\n' kde-wayland
  elif printf '%s' "$desktop" | grep -q gnome; then
    printf '%s\n' gnome-wayland
  else
    printf '%s\n' other-wayland
  fi
}

occ_deploy_input_integration() {
  environment_name=$(occ_input_environment_name)
  profile_target="$OCC_TARGET_HOME/.config/fcitx5/profile"
  profile_needs_rime=false
  if [ -f "$profile_target" ] && ! grep -q '^Name=rime$' "$profile_target"; then
    profile_needs_rime=true
  fi

  occ_deploy_file "$OCC_ASSET_DIR/input-method/fcitx5/environment/$environment_name.conf" \
    "$OCC_TARGET_HOME/.config/environment.d/90-oneclick-input-method.conf" overlay
  occ_deploy_file "$OCC_ASSET_DIR/input-method/fcitx5/profile.block" \
    "$OCC_TARGET_HOME/.profile" managed-block
  occ_deploy_file "$OCC_ASSET_DIR/input-method/fcitx5/profile/default-profile" \
    "$profile_target" create-if-missing
  occ_deploy_file "$OCC_ASSET_DIR/input-method/chromium-compatibility.txt" \
    "$OCC_TARGET_HOME/.config/oneclick/input-method/chromium-compatibility.txt" overlay

  if [ "$environment_name" != kde-wayland ]; then
    occ_deploy_file "$OCC_ASSET_DIR/input-method/fcitx5/autostart/org.fcitx.Fcitx5.desktop" \
      "$OCC_TARGET_HOME/.config/autostart/org.fcitx.Fcitx5.desktop" overlay
  fi

  if [ "$environment_name" = kde-wayland ]; then
    occ_result_warning true true false \
      'KDE Wayland 变量已配置；请在系统设置 → 虚拟键盘中选择 Fcitx 5' \
      'KDE Wayland 必须由 KWin 以虚拟键盘方式启动 Fcitx5，本模块不会伪造该桌面设置'
  elif [ "$profile_needs_rime" = true ]; then
    occ_result_warning true true false \
      '输入法会话变量与启动项已配置；现有 Fcitx5 配置保持不变' \
      '现有 Fcitx5 profile 中未发现 Rime，请在 fcitx5-configtool 中手动添加 Rime'
  else
    occ_result success true true false '输入法会话变量、Rime 默认项与启动项已配置'
  fi
}

occ_verify_input_integration() {
  environment_name=$(occ_input_environment_name)
  test -f "$OCC_TARGET_HOME/.config/environment.d/90-oneclick-input-method.conf"
  grep -q 'OneClickConfiguration:input.integration' "$OCC_TARGET_HOME/.profile"
  test -f "$OCC_TARGET_HOME/.config/fcitx5/profile"
  test -f "$OCC_TARGET_HOME/.config/oneclick/input-method/chromium-compatibility.txt"
  if [ "$environment_name" != kde-wayland ]; then
    test -f "$OCC_TARGET_HOME/.config/autostart/org.fcitx.Fcitx5.desktop"
  fi
}
