#!/bin/sh
set -eu
. "$OCC_DATA_DIR/lib/adapter.sh"
. "$OCC_DATA_DIR/modules/desktop/niri-dms/lib/common.sh"

case "$1" in
  probe)
    test "$OCC_PLATFORM" = ubuntu
    case "$OCC_VERSION" in 26.04|26.04.*|26.10|26.10.*|27.*|28.*) ;; *) printf 'Official DMS PPA support requires Ubuntu 26.04 or newer\n' >&2; exit 1 ;; esac
    command -v apt-get >/dev/null
    occ_require_free_kib 2097152
    ;;
  apply)
    occ_sudo apt-get update
    occ_sudo apt-get install -y software-properties-common
    occ_sudo add-apt-repository -y ppa:avengemedia/danklinux
    occ_sudo add-apt-repository -y ppa:avengemedia/dms
    occ_sudo apt-get update
    occ_sudo apt-get install -y niri dms \
      xdg-desktop-portal-gnome xdg-desktop-portal-gtk \
      wl-clipboard fuzzel grim slurp wf-recorder \
      thunar pavucontrol brightnessctl playerctl cava
    occ_deploy_niri_dms_config
    occ_result_warning true true false 'Ubuntu Niri + DMS 已安装并隔离到 Niri 会话' 'Ubuntu 适配仍为实验性，请注销后从显示管理器选择 Niri 并完成图形验收'
    ;;
  verify)
    occ_verify_niri_dms
    occ_result_warning false true false 'Ubuntu Niri 配置、DMS niri-only 绑定与会话入口验证通过' '尚需在真实 Niri 图形会话验证 Portal、GPU、输入法和 Chromium'
    ;;
  *) exit 64 ;;
esac
