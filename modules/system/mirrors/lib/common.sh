#!/bin/sh

occ_is_shanghai_timezone() {
  [ "$OCC_TIMEZONE" = Asia/Shanghai ]
}

occ_fastest_base() {
  test_path=$1
  shift
  results_file=$(mktemp "${TMPDIR:-/tmp}/oneclickconfiguration-speed.XXXXXX")
  trap 'rm -f -- "$results_file"' 0 1 2 15
  for candidate_base in "$@"; do
    elapsed=$(curl --fail --location --silent --show-error \
      --connect-timeout 4 --max-time 10 --range 0-65535 \
      --output /dev/null --write-out '%{time_starttransfer}' \
      "$candidate_base/$test_path" 2>/dev/null || true)
    case "$elapsed" in
      ''|*[!0-9.]*) printf 'unreachable %s\n' "$candidate_base" >&2 ;;
      *)
        printf '%s %s\n' "$elapsed" "$candidate_base" >> "$results_file"
        printf '%ss %s\n' "$elapsed" "$candidate_base" >&2
        ;;
    esac
  done
  if [ ! -s "$results_file" ]; then
    trap - 0 1 2 15
    rm -f -- "$results_file"
    return 1
  fi
  awk 'NR == 1 || $1 < fastest { fastest=$1; url=$2 } END { print url }' "$results_file"
  trap - 0 1 2 15
  rm -f -- "$results_file"
}

occ_rewrite_apt_sources() {
  selected_base=$1
  changed=false
  for source_file in /etc/apt/sources.list /etc/apt/sources.list.d/*.sources /etc/apt/sources.list.d/*.list; do
    [ -f "$source_file" ] || continue
    occ_backup_system_file "$source_file"
    temporary_file=$(mktemp "${TMPDIR:-/tmp}/oneclickconfiguration-apt.XXXXXX")
    if [ "$OCC_DISTRO" = debian ]; then
      sed -E \
        -e "s#https?://deb\.debian\.org/debian#${selected_base}/debian#g" \
        -e "s#https?://security\.debian\.org/debian-security#${selected_base}/debian-security#g" \
        "$source_file" > "$temporary_file"
    else
      sed -E \
        -e "s#https?://([a-z][a-z]\.)?archive\.ubuntu\.com/ubuntu#${selected_base}/ubuntu#g" \
        -e "s#https?://security\.ubuntu\.com/ubuntu#${selected_base}/ubuntu#g" \
        "$source_file" > "$temporary_file"
    fi
    if ! cmp -s "$source_file" "$temporary_file"; then
      occ_sudo install -m 0644 "$temporary_file" "$source_file"
      changed=true
    fi
    rm -f -- "$temporary_file"
  done
  [ "$changed" = true ]
}

occ_restore_all_apt_sources() {
  for source_file in /etc/apt/sources.list /etc/apt/sources.list.d/*.sources /etc/apt/sources.list.d/*.list; do
    [ -f "$source_file" ] || continue
    occ_restore_system_file "$source_file"
  done
}
