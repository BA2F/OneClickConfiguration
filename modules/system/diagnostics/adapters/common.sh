#!/bin/sh
set -u

phase=${1:-}

case "$phase" in
  probe)
    printf 'platform=%s\n' "${OCC_PLATFORM:-unknown}"
    printf 'arch=%s\n' "${OCC_ARCH:-unknown}"
    printf 'timezone=%s\n' "${OCC_TIMEZONE:-unknown}"
    printf 'desktop=%s\n' "${OCC_DESKTOP:-unknown}"
    printf 'session=%s\n' "${OCC_SESSION_TYPE:-unknown}"
    printf 'filesystem=%s\n' "${OCC_FILESYSTEM:-unknown}"
    for command_name in curl git tar; do
      if command -v "$command_name" >/dev/null 2>&1; then
        printf 'tool.%s=present\n' "$command_name"
      else
        printf 'tool.%s=missing\n' "$command_name"
      fi
    done
    ;;
  apply)
    printf 'diagnostics is read-only; no changes required\n'
    ;;
  verify)
    test -n "${OCC_TARGET_HOME:-}"
    printf 'target_home=%s\n' "$OCC_TARGET_HOME"
    ;;
  *)
    printf 'unsupported phase: %s\n' "$phase" >&2
    exit 64
    ;;
esac
