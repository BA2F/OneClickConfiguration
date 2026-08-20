#!/bin/sh
set -eu
. "$OCC_DATA_DIR/lib/adapter.sh"
. "$OCC_DATA_DIR/modules/desktop/niri-dms/lib/common.sh"
. "$OCC_DATA_DIR/modules/desktop/niri-dms/lib/debian.sh"

case "$1" in
  probe)
    test "$OCC_PLATFORM" = debian
    case "$OCC_VERSION" in 12|12.*|13|13.*) ;; *) printf 'Debian Niri adapter supports Debian 12/13\n' >&2; exit 1 ;; esac
    command -v apt-get >/dev/null
    command -v bash >/dev/null
    occ_require_free_kib 5242880
    ;;
  apply)
    prepared=$(occ_prepare_debian_niri_upstream)
    setup_root=$(printf '%s\n' "$prepared" | sed -n '1p')
    niri_root=$(printf '%s\n' "$prepared" | sed -n '2p')
    occ_backup_system_file /etc/apt/sources.list.d/danklinux.list
    occ_backup_system_file /etc/apt/sources.list.d/avengemedia-dms.list
    occ_backup_system_file /etc/apt/keyrings/danklinux.gpg
    occ_backup_system_file /etc/apt/keyrings/avengemedia-dms.gpg
    HOME="$OCC_TARGET_HOME" PROXY_CONFIGURED=1 NIRI_SRC="$niri_root" bash "$setup_root/01-install-niri.sh"
    HOME="$OCC_TARGET_HOME" PROXY_CONFIGURED=1 bash "$setup_root/02-install-dms.sh"
    occ_install_debian_desktop_utilities
    occ_deploy_niri_dms_config
    occ_result success true true false 'Debian Niri + DMS 已安装并作为独立会话配置；请注销后选择 Niri'
    ;;
  verify)
    occ_verify_niri_dms
    occ_result success false true false 'Debian Niri 配置、DMS niri-only 绑定与会话入口验证通过'
    ;;
  *) exit 64 ;;
esac
