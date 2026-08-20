#!/bin/sh

occ_rime_dir() {
  if [ "$OCC_PLATFORM" = macos ]; then
    printf '%s\n' "$OCC_TARGET_HOME/Library/Rime"
  else
    printf '%s\n' "$OCC_TARGET_HOME/.local/share/fcitx5/rime"
  fi
}

occ_stage_rime_root() {
  source_root=$1
  stage_root=$2
  shift 2
  mkdir -p "$stage_root"
  for source_file in "$source_root"/*.yaml "$source_root"/*.txt "$source_root"/version.txt; do
    [ -f "$source_file" ] || continue
    [ "$(basename "$source_file")" = custom_phrase.txt ] && continue
    cp "$source_file" "$stage_root/"
  done
  for source_dir in "$@"; do
    if [ -d "$source_root/$source_dir" ]; then
      cp -R "$source_root/$source_dir" "$stage_root/"
    fi
  done
}

occ_install_large_user_file() {
  source_file=$1
  target_file=$2
  expected_sha=$3
  if [ -f "$target_file" ] && [ "$(occ_sha256 "$target_file")" = "$expected_sha" ]; then
    return 0
  fi
  if [ -f "$target_file" ]; then
    relative_path=${target_file#"$OCC_TARGET_HOME"/}
    backup_file="$OCC_BACKUP_DIR/$OCC_MODULE_ID/$relative_path"
    mkdir -p "$(dirname "$backup_file")"
    [ -e "$backup_file" ] || cp "$target_file" "$backup_file"
  fi
  target_dir=$(dirname "$target_file")
  mkdir -p "$target_dir"
  temporary_file=$(mktemp "$target_dir/.oneclickconfiguration.XXXXXX")
  trap 'rm -f -- "$temporary_file"' 0 1 2 15
  install -m 0644 "$source_file" "$temporary_file"
  mv -f "$temporary_file" "$target_file"
  trap - 0 1 2 15
}

occ_install_wanxiang() {
  scheme_asset=$1
  occ_load_locks
  rime_dir=$(occ_rime_dir)
  grammar_target="$rime_dir/wanxiang-lts-zh-hans.gram"
  grammar_ready=false
  if [ -f "$grammar_target" ] && [ "$(occ_sha256 "$grammar_target")" = "$RIME_WANXIANG_GRAMMAR_SHA256" ]; then
    grammar_ready=true
  fi
  if [ "$grammar_ready" = false ]; then
    # Includes the 401 MiB model, extraction workspace, backup headroom and final files.
    occ_require_free_kib 1048576
  fi

  temp_dir=$(occ_temp_dir)
  trap 'occ_remove_temp_dir "$temp_dir"' 0 1 2 15
  occ_download "$RIME_WANXIANG_BASE_URL" "$RIME_WANXIANG_BASE_SHA256" "$temp_dir/wanxiang.zip"
  mkdir -p "$temp_dir/source" "$temp_dir/stage"
  unzip -q "$temp_dir/wanxiang.zip" -d "$temp_dir/source"
  occ_stage_rime_root "$temp_dir/source" "$temp_dir/stage" lua dicts
  occ_deploy_external_tree "$temp_dir/stage" "$rime_dir" "$temp_dir"
  if [ -f "$temp_dir/source/custom_phrase.txt" ]; then
    occ_deploy_external_file "$temp_dir/source/custom_phrase.txt" "$rime_dir/custom_phrase.txt" "$temp_dir" create-if-missing
  fi
  occ_deploy_file "$scheme_asset" "$rime_dir/wanxiang.custom.yaml" overlay

  if [ "$grammar_ready" = false ]; then
    occ_download "$RIME_WANXIANG_GRAMMAR_URL" "$RIME_WANXIANG_GRAMMAR_SHA256" "$temp_dir/wanxiang-lts-zh-hans.gram"
    occ_install_large_user_file "$temp_dir/wanxiang-lts-zh-hans.gram" "$grammar_target" "$RIME_WANXIANG_GRAMMAR_SHA256"
  fi
  occ_remove_temp_dir "$temp_dir"
  trap - 0 1 2 15
}

occ_install_rime_ice() {
  occ_load_locks
  rime_dir=$(occ_rime_dir)
  grammar_target="$rime_dir/wanxiang-lts-zh-hans.gram"
  grammar_ready=false
  if [ -f "$grammar_target" ] && [ "$(occ_sha256 "$grammar_target")" = "$RIME_WANXIANG_GRAMMAR_SHA256" ]; then
    grammar_ready=true
  fi
  if [ "$grammar_ready" = false ]; then
    occ_require_free_kib 1048576
  fi

  temp_dir=$(occ_temp_dir)
  trap 'occ_remove_temp_dir "$temp_dir"' 0 1 2 15
  occ_download "$RIME_ICE_URL" "$RIME_ICE_SHA256" "$temp_dir/rime-ice.tar.gz"
  mkdir -p "$temp_dir/source" "$temp_dir/stage"
  tar -xzf "$temp_dir/rime-ice.tar.gz" -C "$temp_dir/source" --strip-components=1
  occ_stage_rime_root "$temp_dir/source" "$temp_dir/stage" lua opencc cn_dicts en_dicts
  occ_deploy_external_tree "$temp_dir/stage" "$rime_dir" "$temp_dir"
  if [ -f "$temp_dir/source/custom_phrase.txt" ]; then
    occ_deploy_external_file "$temp_dir/source/custom_phrase.txt" "$rime_dir/custom_phrase.txt" "$temp_dir" create-if-missing
  fi
  occ_deploy_file "$OCC_ASSET_DIR/input-method/rime/ice-grammar/rime_ice.custom.yaml" "$rime_dir/rime_ice.custom.yaml" overlay

  if [ "$grammar_ready" = false ]; then
    occ_download "$RIME_WANXIANG_GRAMMAR_URL" "$RIME_WANXIANG_GRAMMAR_SHA256" "$temp_dir/wanxiang-lts-zh-hans.gram"
    occ_install_large_user_file "$temp_dir/wanxiang-lts-zh-hans.gram" "$grammar_target" "$RIME_WANXIANG_GRAMMAR_SHA256"
  fi
  occ_remove_temp_dir "$temp_dir"
  trap - 0 1 2 15
}

occ_reload_rime() {
  if [ "$OCC_PLATFORM" = macos ]; then
    squirrel_binary='/Library/Input Methods/Squirrel.app/Contents/MacOS/Squirrel'
    if [ -x "$squirrel_binary" ]; then
      "$squirrel_binary" --reload >/dev/null 2>&1 || true
    fi
  elif command -v fcitx5-remote >/dev/null 2>&1; then
    fcitx5-remote -r >/dev/null 2>&1 || true
  fi
}

occ_verify_wanxiang() {
  expected_algebra=$1
  occ_load_locks
  rime_dir=$(occ_rime_dir)
  test -f "$rime_dir/wanxiang.schema.yaml"
  test -d "$rime_dir/dicts"
  grep -q "$expected_algebra" "$rime_dir/wanxiang.custom.yaml"
  test "$(occ_sha256 "$rime_dir/wanxiang-lts-zh-hans.gram")" = "$RIME_WANXIANG_GRAMMAR_SHA256"
}

occ_verify_rime_ice() {
  occ_load_locks
  rime_dir=$(occ_rime_dir)
  test -f "$rime_dir/rime_ice.schema.yaml"
  test -d "$rime_dir/cn_dicts"
  grep -q 'language: wanxiang-lts-zh-hans' "$rime_dir/rime_ice.custom.yaml"
  test "$(occ_sha256 "$rime_dir/wanxiang-lts-zh-hans.gram")" = "$RIME_WANXIANG_GRAMMAR_SHA256"
}
