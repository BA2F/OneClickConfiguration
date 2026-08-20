#!/bin/sh
set -eu
. "$OCC_DATA_DIR/lib/adapter.sh"
. "$OCC_DATA_DIR/modules/external/lib/shorin.sh"

source_dir="$OCC_RUN_DIR/external/shorin-latest"

case "$1" in
  probe)
    test "$OCC_PLATFORM" = arch
    test "$OCC_ARCH" = amd64 || { printf 'SHORiN supports amd64/x86_64 only\n' >&2; exit 1; }
    command -v bash >/dev/null
    command -v git >/dev/null
    git ls-remote https://github.com/SHORiN-KiWATA/shorin-arch-setup.git HEAD >/dev/null
    ;;
  apply)
    mkdir -p "$OCC_RUN_DIR/external"
    if [ ! -d "$source_dir/.git" ]; then
      git clone --depth 1 https://github.com/SHORiN-KiWATA/shorin-arch-setup.git "$source_dir"
      git -C "$source_dir" rev-parse HEAD > "$source_dir/.oneclick-shorin-commit"
    fi
    actual_commit=$(sed -n '1p' "$source_dir/.oneclick-shorin-commit")
    test "$(git -C "$source_dir" rev-parse HEAD)" = "$actual_commit"
    printf 'Unverified SHORiN commit: %s\n' "$actual_commit"
    occ_run_shorin_source "$source_dir"
    occ_result_warning true false true "SHORiN 上游提交 $actual_commit 执行完毕；自动重启已延后" '这是未验证的上游最新版，结果不可由本项目版本锁复现'
    ;;
  verify)
    test -d "$source_dir/.git"
    actual_commit=$(sed -n '1p' "$source_dir/.oneclick-shorin-commit")
    test "$(git -C "$source_dir" rev-parse HEAD)" = "$actual_commit"
    occ_result_warning false false true "SHORiN 上游提交 $actual_commit 外层验证完成，建议重启" '高级最新版只保证记录实际 commit，不保证本项目兼容性'
    ;;
  *) exit 64 ;;
esac
