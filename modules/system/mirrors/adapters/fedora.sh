#!/bin/sh
set -eu
. "$OCC_DATA_DIR/lib/adapter.sh"
. "$OCC_DATA_DIR/modules/system/mirrors/lib/common.sh"

case "$1" in
  probe) command -v dnf >/dev/null ;;
  apply)
    if ! occ_is_shanghai_timezone; then
      occ_result success false false false '非 Asia/Shanghai 时区，保持 Fedora metalink 默认策略'
      exit 0
    fi
    occ_set_system_key /etc/dnf/dnf.conf fastestmirror True
    occ_set_system_key /etc/dnf/dnf.conf max_parallel_downloads 10
    if occ_sudo dnf makecache --refresh -y; then
      occ_result success true false false '已启用 Fedora 原生 fastestmirror 并刷新 metalink 缓存'
    else
      occ_restore_system_file /etc/dnf/dnf.conf
      occ_result_warning false false false 'Fedora 镜像刷新失败，已恢复 dnf.conf' '保留 Fedora 签名与 metalink 默认配置'
    fi
    ;;
  verify)
    occ_sudo dnf makecache -y
    occ_result success false false false 'Fedora 仓库元数据可用'
    ;;
  *) exit 64 ;;
esac
