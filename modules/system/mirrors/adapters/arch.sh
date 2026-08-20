#!/bin/sh
set -eu
. "$OCC_DATA_DIR/lib/adapter.sh"
. "$OCC_DATA_DIR/modules/system/mirrors/lib/common.sh"

case "$1" in
  probe)
    command -v pacman >/dev/null
    if occ_is_shanghai_timezone; then
      curl --fail --silent --show-error --connect-timeout 4 --max-time 10 --output /dev/null https://archlinux.org/mirrors/status/json/ || true
    fi
    ;;
  apply)
    if ! occ_is_shanghai_timezone; then
      occ_result success false false false '非 Asia/Shanghai 时区，保持当前 Arch 镜像'
      exit 0
    fi
    occ_backup_system_file /etc/pacman.d/mirrorlist
    if ! command -v reflector >/dev/null 2>&1; then
      occ_sudo pacman -Sy --needed --noconfirm reflector
    fi
    if occ_sudo reflector --country China --protocol https --age 24 --latest 30 --sort rate --save /etc/pacman.d/mirrorlist && occ_sudo pacman -Syy; then
      occ_result success true false false '已用 Reflector 测速并切换 Arch 中国 HTTPS 镜像'
    else
      occ_restore_system_file /etc/pacman.d/mirrorlist
      occ_result_warning false false false 'Arch 镜像测速失败，已恢复并保留原源' '后续模块将继续使用原 pacman mirrorlist'
    fi
    ;;
  verify)
    test -s /etc/pacman.d/mirrorlist
    occ_result success false false false 'pacman mirrorlist 可用'
    ;;
  *) exit 64 ;;
esac
