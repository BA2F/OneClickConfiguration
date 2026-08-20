#!/bin/sh

occ_sudo() {
  if [ "$(id -u)" -eq 0 ]; then
    "$@"
  else
    sudo -n "$@"
  fi
}

occ_json_escape() {
  awk 'BEGIN { ORS="" } { if (NR > 1) printf "\\n"; gsub(/\\/, "\\\\"); gsub(/\"/, "\\\""); printf "%s", $0 }'
}

occ_result() {
  result_status=$1
  result_changed=$2
  result_relogin=$3
  result_reboot=$4
  result_summary=$5
  escaped_summary=$(printf '%s' "$result_summary" | occ_json_escape)
  printf '{"status":"%s","changed":%s,"summary":"%s","needs_relogin":%s,"needs_reboot":%s}\n' \
    "$result_status" "$result_changed" "$escaped_summary" "$result_relogin" "$result_reboot" > "$OCC_RESULT_FILE"
}

occ_result_warning() {
  result_changed=$1
  result_relogin=$2
  result_reboot=$3
  result_summary=$4
  result_warning=$5
  escaped_summary=$(printf '%s' "$result_summary" | occ_json_escape)
  escaped_warning=$(printf '%s' "$result_warning" | occ_json_escape)
  printf '{"status":"success_with_warnings","changed":%s,"summary":"%s","warnings":["%s"],"needs_relogin":%s,"needs_reboot":%s}\n' \
    "$result_changed" "$escaped_summary" "$escaped_warning" "$result_relogin" "$result_reboot" > "$OCC_RESULT_FILE"
}

occ_load_locks() {
  lock_file="$OCC_DATA_DIR/locks/downloads.env"
  if [ ! -f "$lock_file" ]; then
    printf 'download lock file missing: %s\n' "$lock_file" >&2
    return 1
  fi
  # The lock file ships with this release and contains assignments only.
  # shellcheck disable=SC1090
  . "$lock_file"
}

occ_brew_path() {
  if command -v brew >/dev/null 2>&1; then
    command -v brew
  elif [ -x /opt/homebrew/bin/brew ]; then
    printf '%s\n' /opt/homebrew/bin/brew
  elif [ -x /usr/local/bin/brew ]; then
    printf '%s\n' /usr/local/bin/brew
  else
    return 1
  fi
}

occ_brew() {
  brew_binary=$(occ_brew_path)
  "$brew_binary" "$@"
}

occ_sha256() {
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$1" | awk '{print $1}'
  else
    shasum -a 256 "$1" | awk '{print $1}'
  fi
}

occ_download() {
  download_url=$1
  expected_sha=$2
  output_file=$3
  curl --fail --location --silent --show-error --retry 3 --connect-timeout 20 --output "$output_file" "$download_url"
  actual_sha=$(occ_sha256 "$output_file")
  if [ "$actual_sha" != "$expected_sha" ]; then
    printf 'checksum mismatch for %s\nexpected=%s\nactual=%s\n' "$download_url" "$expected_sha" "$actual_sha" >&2
    return 1
  fi
}

occ_temp_dir() {
  temp_root=${TMPDIR:-/tmp}
  temp_root=${temp_root%/}
  mktemp -d "$temp_root/oneclickconfiguration.XXXXXX"
}

occ_remove_temp_dir() {
  temp_path=$1
  temp_root=${TMPDIR:-/tmp}
  temp_root=${temp_root%/}
  case "$temp_path" in
    "$temp_root"/oneclickconfiguration.*) rm -rf -- "$temp_path" ;;
    *) printf 'refusing to remove unexpected temporary path: %s\n' "$temp_path" >&2; return 1 ;;
  esac
}

occ_deploy_file() {
  source_path=$1
  target_path=$2
  deploy_mode=${3:-overlay}
  "$OCC_EXECUTABLE" internal deploy \
    --source "$source_path" \
    --target "$target_path" \
    --mode "$deploy_mode" \
    --module "$OCC_MODULE_ID" \
    --home "$OCC_TARGET_HOME" \
    --asset-root "$OCC_ASSET_DIR" \
    --backup-root "$OCC_BACKUP_DIR" \
    --manifest "$OCC_CHANGE_MANIFEST"
}

occ_deploy_tree() {
  source_path=$1
  target_path=$2
  "$OCC_EXECUTABLE" internal deploy \
    --source "$source_path" \
    --target "$target_path" \
    --mode overlay \
    --tree \
    --module "$OCC_MODULE_ID" \
    --home "$OCC_TARGET_HOME" \
    --asset-root "$OCC_ASSET_DIR" \
    --backup-root "$OCC_BACKUP_DIR" \
    --manifest "$OCC_CHANGE_MANIFEST"
}

occ_deploy_external_tree() {
  source_path=$1
  target_path=$2
  source_root=$3
  "$OCC_EXECUTABLE" internal deploy \
    --source "$source_path" \
    --target "$target_path" \
    --mode overlay \
    --tree \
    --module "$OCC_MODULE_ID" \
    --home "$OCC_TARGET_HOME" \
    --asset-root "$source_root" \
    --backup-root "$OCC_BACKUP_DIR" \
    --manifest "$OCC_CHANGE_MANIFEST"
}

occ_deploy_external_file() {
  source_path=$1
  target_path=$2
  source_root=$3
  deploy_mode=${4:-overlay}
  "$OCC_EXECUTABLE" internal deploy \
    --source "$source_path" \
    --target "$target_path" \
    --mode "$deploy_mode" \
    --module "$OCC_MODULE_ID" \
    --home "$OCC_TARGET_HOME" \
    --asset-root "$source_root" \
    --backup-root "$OCC_BACKUP_DIR" \
    --manifest "$OCC_CHANGE_MANIFEST"
}

occ_available_kib() {
  df -Pk "$OCC_TARGET_HOME" | awk 'NR == 2 { print $4 }'
}

occ_require_free_kib() {
  required_kib=$1
  available_kib=$(occ_available_kib)
  if [ -z "$available_kib" ] || [ "$available_kib" -lt "$required_kib" ]; then
    printf 'insufficient free space: need at least %s KiB, available %s KiB\n' "$required_kib" "${available_kib:-unknown}" >&2
    return 1
  fi
}

occ_backup_system_file() {
  system_path=$1
  if [ ! -e "$system_path" ]; then
    return 0
  fi
  relative_path=${system_path#/}
  backup_path="$OCC_BACKUP_DIR/$OCC_MODULE_ID/system/$relative_path"
  mkdir -p "$(dirname "$backup_path")"
  if [ ! -e "$backup_path" ]; then
    occ_sudo cat "$system_path" > "$backup_path"
    chmod 600 "$backup_path"
  fi
}

occ_restore_system_file() {
  system_path=$1
  relative_path=${system_path#/}
  backup_path="$OCC_BACKUP_DIR/$OCC_MODULE_ID/system/$relative_path"
  if [ -f "$backup_path" ]; then
    occ_sudo install -m 0644 "$backup_path" "$system_path"
  fi
}

occ_set_system_key() {
  target_path=$1
  key_name=$2
  key_value=$3
  occ_backup_system_file "$target_path"
  temporary_file=$(mktemp "${TMPDIR:-/tmp}/oneclickconfiguration-key.XXXXXX")
  if [ -f "$target_path" ]; then
    occ_sudo cat "$target_path" > "$temporary_file"
  fi
  awk -v key="$key_name" -v value="$key_value" '
    BEGIN { replaced = 0 }
    $0 ~ "^[[:space:]]*" key "=" { if (!replaced) print key "=" value; replaced = 1; next }
    { print }
    END { if (!replaced) print key "=" value }
  ' "$temporary_file" > "$temporary_file.new"
  occ_sudo install -m 0644 "$temporary_file.new" "$target_path"
  rm -f -- "$temporary_file" "$temporary_file.new"
}

occ_install_starship_locked() {
  occ_load_locks
  case "$OCC_ARCH" in
    amd64) starship_url=$STARSHIP_AMD64_URL; starship_sha=$STARSHIP_AMD64_SHA256 ;;
    arm64) starship_url=$STARSHIP_ARM64_URL; starship_sha=$STARSHIP_ARM64_SHA256 ;;
    *) printf 'unsupported Starship architecture: %s\n' "$OCC_ARCH" >&2; return 1 ;;
  esac
  temp_dir=$(occ_temp_dir)
  trap 'occ_remove_temp_dir "$temp_dir"' 0 1 2 15
  occ_download "$starship_url" "$starship_sha" "$temp_dir/starship.tar.gz"
  tar -xzf "$temp_dir/starship.tar.gz" -C "$temp_dir"
  occ_sudo install -m 0755 "$temp_dir/starship" /usr/local/bin/starship
  occ_remove_temp_dir "$temp_dir"
  trap - 0 1 2 15
}

occ_install_nerd_font_locked() {
  occ_load_locks
  target_dir="$OCC_TARGET_HOME/.local/share/fonts/oneclick/JetBrainsMono-$NERD_FONTS_VERSION"
  if [ -f "$target_dir/JetBrainsMonoNerdFont-Regular.ttf" ]; then
    return 0
  fi
  temp_dir=$(occ_temp_dir)
  trap 'occ_remove_temp_dir "$temp_dir"' 0 1 2 15
  occ_download "$NERD_FONTS_JETBRAINS_URL" "$NERD_FONTS_JETBRAINS_SHA256" "$temp_dir/font.tar.xz"
  mkdir -p "$target_dir"
  tar -xJf "$temp_dir/font.tar.xz" -C "$target_dir"
  occ_remove_temp_dir "$temp_dir"
  trap - 0 1 2 15
}

occ_install_ghostty_deb_locked() {
  occ_load_locks
  ghostty_url=''
  ghostty_sha=''
  case "$OCC_DISTRO:$OCC_VERSION:$OCC_CODENAME:$OCC_ARCH" in
    ubuntu:24.04:*:amd64) ghostty_url=$GHOSTTY_UBUNTU_2404_AMD64_URL; ghostty_sha=$GHOSTTY_UBUNTU_2404_AMD64_SHA256 ;;
    ubuntu:24.04:*:arm64) ghostty_url=$GHOSTTY_UBUNTU_2404_ARM64_URL; ghostty_sha=$GHOSTTY_UBUNTU_2404_ARM64_SHA256 ;;
    ubuntu:25.10:*:amd64) ghostty_url=$GHOSTTY_UBUNTU_2510_AMD64_URL; ghostty_sha=$GHOSTTY_UBUNTU_2510_AMD64_SHA256 ;;
    ubuntu:25.10:*:arm64) ghostty_url=$GHOSTTY_UBUNTU_2510_ARM64_URL; ghostty_sha=$GHOSTTY_UBUNTU_2510_ARM64_SHA256 ;;
    ubuntu:26.04:*:amd64) ghostty_url=$GHOSTTY_UBUNTU_2604_AMD64_URL; ghostty_sha=$GHOSTTY_UBUNTU_2604_AMD64_SHA256 ;;
    ubuntu:26.04:*:arm64) ghostty_url=$GHOSTTY_UBUNTU_2604_ARM64_URL; ghostty_sha=$GHOSTTY_UBUNTU_2604_ARM64_SHA256 ;;
    debian:*:trixie:amd64) ghostty_url=$GHOSTTY_DEBIAN_TRIXIE_AMD64_URL; ghostty_sha=$GHOSTTY_DEBIAN_TRIXIE_AMD64_SHA256 ;;
    debian:*:trixie:arm64) ghostty_url=$GHOSTTY_DEBIAN_TRIXIE_ARM64_URL; ghostty_sha=$GHOSTTY_DEBIAN_TRIXIE_ARM64_SHA256 ;;
    debian:*:forky:amd64) ghostty_url=$GHOSTTY_DEBIAN_FORKY_AMD64_URL; ghostty_sha=$GHOSTTY_DEBIAN_FORKY_AMD64_SHA256 ;;
    debian:*:forky:arm64) ghostty_url=$GHOSTTY_DEBIAN_FORKY_ARM64_URL; ghostty_sha=$GHOSTTY_DEBIAN_FORKY_ARM64_SHA256 ;;
    *) printf 'Ghostty community package is not locked for %s %s/%s (%s)\n' "$OCC_DISTRO" "$OCC_VERSION" "$OCC_CODENAME" "$OCC_ARCH" >&2; return 1 ;;
  esac
  temp_dir=$(occ_temp_dir)
  trap 'occ_remove_temp_dir "$temp_dir"' 0 1 2 15
  occ_download "$ghostty_url" "$ghostty_sha" "$temp_dir/ghostty.deb"
  occ_sudo apt-get install -y "$temp_dir/ghostty.deb"
  occ_remove_temp_dir "$temp_dir"
  trap - 0 1 2 15
}
