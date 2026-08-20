#!/bin/sh
set -eu
. "$OCC_DATA_DIR/lib/adapter.sh"
. "$OCC_DATA_DIR/modules/system/mirrors/lib/common.sh"

occ_select_apt_base() {
  if [ "$OCC_DISTRO" = debian ]; then
    occ_fastest_base "debian/dists/$OCC_CODENAME/InRelease" \
      https://deb.debian.org \
      https://mirrors.tuna.tsinghua.edu.cn \
      https://mirrors.ustc.edu.cn
  else
    occ_fastest_base "ubuntu/dists/$OCC_CODENAME/InRelease" \
      https://archive.ubuntu.com \
      https://mirrors.tuna.tsinghua.edu.cn \
      https://mirrors.ustc.edu.cn
  fi
}

case "$1" in
  probe)
    command -v apt-get >/dev/null
    if occ_is_shanghai_timezone; then
      occ_select_apt_base >/dev/null || true
    fi
    ;;
  apply)
    if ! occ_is_shanghai_timezone; then
      occ_result success false false false '非 Asia/Shanghai 时区，保持当前 APT 源'
      exit 0
    fi
    selected_base=$(occ_select_apt_base || true)
    if [ -z "$selected_base" ]; then
      occ_result_warning false false false 'APT 镜像均不可达，保留原源' '未修改任何 sources 文件'
      exit 0
    fi
    case "$selected_base" in
      https://deb.debian.org|https://archive.ubuntu.com)
        occ_result success false false false '官方 APT 源测速最佳，保持当前配置'
        ;;
      *)
        if occ_rewrite_apt_sources "$selected_base"; then
          if occ_sudo apt-get update; then
            occ_result success true false false "已切换并验证 APT 镜像：$selected_base"
          else
            occ_restore_all_apt_sources
            occ_sudo apt-get update || true
            occ_result_warning false false false '新 APT 镜像验证失败，已恢复原源' "候选镜像：$selected_base"
          fi
        else
          occ_result success false false false '当前 sources 未包含可安全替换的官方源，保持不变'
        fi
        ;;
    esac
    ;;
  verify)
    occ_sudo apt-get update
    occ_result success false false false 'APT 索引刷新与签名验证通过'
    ;;
  *) exit 64 ;;
esac
