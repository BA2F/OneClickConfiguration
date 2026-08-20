#!/bin/sh
set -eu
. "$OCC_DATA_DIR/lib/adapter.sh"
. "$OCC_DATA_DIR/modules/desktop/niri-dms/lib/common.sh"

case "$1" in
  probe)
    test "$OCC_PLATFORM" = fedora
    command -v dnf >/dev/null
    occ_require_free_kib 2097152
    ;;
  apply)
    occ_sudo dnf install -y dnf-plugins-core
    occ_sudo dnf copr enable -y avengemedia/dms
    occ_sudo dnf install -y niri dms
    occ_install_fedora_desktop_utilities
    occ_deploy_niri_dms_config
    occ_result_warning true true false 'Fedora Niri + DMS 已安装并隔离到 Niri 会话' 'Fedora 适配仍为实验性，请注销后验证 SELinux、Portal、GPU、输入法和 Chromium'
    ;;
  verify)
    occ_verify_niri_dms
    occ_result_warning false true false 'Fedora Niri 配置、DMS niri-only 绑定与会话入口验证通过' '尚需在真实 Niri 图形会话完成 Fedora 专项验收'
    ;;
  *) exit 64 ;;
esac
