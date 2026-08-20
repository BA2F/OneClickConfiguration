#!/bin/sh
set -eu
. "$OCC_DATA_DIR/lib/adapter.sh"
. "$OCC_DATA_DIR/modules/external/lib/shorin.sh"

source_dir="$OCC_RUN_DIR/external/shorin-fixed"
archive_file="$OCC_RUN_DIR/external/shorin-fixed.tar.gz"

case "$1" in
  probe)
    test "$OCC_PLATFORM" = arch
    test "$OCC_ARCH" = amd64 || { printf 'SHORiN supports amd64/x86_64 only\n' >&2; exit 1; }
    command -v bash >/dev/null
    command -v curl >/dev/null
    ;;
  apply)
    occ_load_locks
    mkdir -p "$OCC_RUN_DIR/external"
    if [ ! -f "$source_dir/install.sh" ]; then
      occ_download "$SHORIN_ARCH_URL" "$SHORIN_ARCH_SHA256" "$archive_file"
      mkdir -p "$source_dir"
      tar -xzf "$archive_file" -C "$source_dir" --strip-components=1
      printf '%s\n' "$SHORIN_ARCH_COMMIT" > "$source_dir/.oneclick-shorin-commit"
    fi
    test "$(sed -n '1p' "$source_dir/.oneclick-shorin-commit")" = "$SHORIN_ARCH_COMMIT"
    occ_run_shorin_source "$source_dir"
    occ_result success true false true "SHORiN 固定提交 $SHORIN_ARCH_COMMIT 执行完毕；自动重启已延后"
    ;;
  verify)
    occ_load_locks
    test -f "$source_dir/install.sh"
    test "$(sed -n '1p' "$source_dir/.oneclick-shorin-commit")" = "$SHORIN_ARCH_COMMIT"
    command -v pacman >/dev/null
    occ_result success false false true "SHORiN 固定提交 $SHORIN_ARCH_COMMIT 外层验证完成，建议重启"
    ;;
  *) exit 64 ;;
esac
