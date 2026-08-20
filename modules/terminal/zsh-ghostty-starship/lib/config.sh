#!/bin/sh

occ_deploy_terminal_config() {
  occ_deploy_file "$OCC_ASSET_DIR/terminal/zsh/default/init.zsh" "$OCC_TARGET_HOME/.config/oneclick/zsh/init.zsh" overlay
  occ_deploy_file "$OCC_ASSET_DIR/terminal/zsh/default/zshrc.block" "$OCC_TARGET_HOME/.zshrc" managed-block
  occ_deploy_file "$OCC_ASSET_DIR/terminal/starship/default/starship.toml" "$OCC_TARGET_HOME/.config/starship.toml" overlay
  if [ "$OCC_PLATFORM" = macos ]; then
    ghostty_target="$OCC_TARGET_HOME/Library/Application Support/com.mitchellh.ghostty/config.ghostty"
  else
    ghostty_target="$OCC_TARGET_HOME/.config/ghostty/config.ghostty"
  fi
  occ_deploy_file "$OCC_ASSET_DIR/terminal/ghostty/default/config.ghostty" "$ghostty_target" overlay
}

occ_verify_terminal_config() {
  test -f "$OCC_TARGET_HOME/.config/oneclick/zsh/init.zsh"
  grep -q 'OneClickConfiguration:terminal.zsh-ghostty-starship' "$OCC_TARGET_HOME/.zshrc"
  test -f "$OCC_TARGET_HOME/.config/starship.toml"
  if [ "$OCC_PLATFORM" = macos ]; then
    test -f "$OCC_TARGET_HOME/Library/Application Support/com.mitchellh.ghostty/config.ghostty"
  else
    test -f "$OCC_TARGET_HOME/.config/ghostty/config.ghostty"
  fi
}

occ_set_linux_zsh_default() {
  zsh_path=$(command -v zsh)
  current_shell=$(getent passwd "$OCC_TARGET_USER" | awk -F: '{print $7}')
  if [ "$current_shell" != "$zsh_path" ]; then
    occ_sudo usermod --shell "$zsh_path" "$OCC_TARGET_USER"
  fi
}
