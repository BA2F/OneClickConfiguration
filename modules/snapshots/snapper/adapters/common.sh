#!/bin/sh
set -eu
. "$OCC_DATA_DIR/lib/adapter.sh"
. "$OCC_DATA_DIR/modules/snapshots/snapper/lib/common.sh"

case "$1" in
  probe)
    command -v findmnt >/dev/null
    root_fstype=$(findmnt -n -o FSTYPE /)
    if [ "$root_fstype" != btrfs ]; then
      printf 'Snapper transaction requires Btrfs root; detected %s\n' "$root_fstype" >&2
      exit 1
    fi
    findmnt -n -o SOURCE,OPTIONS / || true
    findmnt -n -o SOURCE,FSTYPE,OPTIONS /boot 2>/dev/null || true
    ;;
  apply)
    occ_install_snapper_package
    if ! occ_sudo snapper -c root get-config >/dev/null 2>&1; then
      if [ -e /.snapshots ]; then
        printf '/.snapshots already exists but Snapper root config is missing; refusing to delete or repurpose it\n' >&2
        exit 1
      fi
      occ_sudo snapper -c root create-config /
    fi
    occ_sudo snapper -c root set-config \
      TIMELINE_CREATE=yes TIMELINE_CLEANUP=yes \
      NUMBER_CLEANUP=yes NUMBER_MIN_AGE=1800 NUMBER_LIMIT=10 NUMBER_LIMIT_IMPORTANT=5 \
      TIMELINE_MIN_AGE=1800 TIMELINE_LIMIT_HOURLY=3 TIMELINE_LIMIT_DAILY=7 \
      TIMELINE_LIMIT_WEEKLY=4 TIMELINE_LIMIT_MONTHLY=3 TIMELINE_LIMIT_YEARLY=0
    occ_sudo systemctl enable --now snapper-cleanup.timer snapper-timeline.timer
    pre_description=$(occ_snapper_description pre)
    occ_snapper_create_once "$pre_description"
    occ_result success true false false "Snapper root 已就绪并创建前置快照：$pre_description"
    ;;
  verify)
    occ_sudo snapper -c root get-config >/dev/null
    pre_description=$(occ_snapper_description pre)
    occ_snapper_has_description "$pre_description"
    occ_sudo systemctl is-enabled snapper-cleanup.timer >/dev/null
    occ_sudo systemctl is-enabled snapper-timeline.timer >/dev/null
    occ_result success false false false 'Snapper root 配置、前置快照和清理定时器验证通过'
    ;;
  finalize)
    outcome=${OCC_RUN_OUTCOME:-partial}
    post_description=$(occ_snapper_description "post-$outcome")
    occ_snapper_create_once "$post_description"
    occ_result success true false false "已创建运行收尾快照：$post_description"
    ;;
  *) exit 64 ;;
esac
