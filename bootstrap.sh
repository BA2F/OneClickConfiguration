#!/bin/sh
set -eu
LC_ALL=C
export LC_ALL

REPOSITORY=${OCC_REPOSITORY:-BA2F/OneClickConfiguration}

fail() {
  printf 'bootstrap: %s\n' "$*" >&2
  exit 1
}

sha256_file() {
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$1" | awk '{print $1}'
  else
    shasum -a 256 "$1" | awk '{print $1}'
  fi
}

cleanup_bootstrap_temp() {
  case "${bootstrap_temp:-}" in
    "$bootstrap_temp_root"/oneclick-bootstrap.*) rm -rf -- "$bootstrap_temp" ;;
  esac
}

script_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
case "$(uname -s)" in
  Linux) release_os=linux ;;
  Darwin) release_os=macos ;;
  *) fail "unsupported operating system: $(uname -s)" ;;
esac
case "$(uname -m)" in
  x86_64|amd64) release_arch=amd64 ;;
  arm64|aarch64) release_arch=arm64 ;;
  *) fail "unsupported architecture: $(uname -m)" ;;
esac

local_binary="$script_dir/bin/oneclick-$release_os-$release_arch"
if [ -x "$local_binary" ] && [ -d "$script_dir/modules" ]; then
  exec "$local_binary" --data-dir "$script_dir" "$@"
fi

asset_name="oneclick-$release_os-$release_arch.tar.gz"
local_release_base=''
if [ -f "$script_dir/dist/checksums.txt" ] && [ -f "$script_dir/dist/$asset_name" ]; then
  local_release_base="file://$script_dir/dist"
fi

# Development checkout fallback. Prefer an already-built local release so a
# completed checkout remains runnable after its temporary Go toolchain is gone.
if [ -z "$local_release_base" ] && [ -f "$script_dir/go.mod" ] && [ -d "$script_dir/cmd/oneclick" ] && command -v go >/dev/null 2>&1; then
  development_dir="$script_dir/.tmp/bootstrap"
  mkdir -p "$development_dir"
  development_binary="$development_dir/oneclick-$release_os-$release_arch"
  printf 'bootstrap: building development binary with local Go toolchain...\n'
  (cd "$script_dir" && CGO_ENABLED=0 go build -trimpath -o "$development_binary" ./cmd/oneclick)
  exec "$development_binary" --data-dir "$script_dir" "$@"
fi

command -v curl >/dev/null 2>&1 || fail 'curl is required to download the release bundle'
command -v tar >/dev/null 2>&1 || fail 'tar is required to extract the release bundle'

if [ -n "${OCC_RELEASE_BASE_URL:-}" ]; then
  release_base=${OCC_RELEASE_BASE_URL%/}
elif [ -n "$local_release_base" ]; then
  release_base=$local_release_base
elif [ -n "${OCC_VERSION:-}" ]; then
  release_base="https://github.com/$REPOSITORY/releases/download/$OCC_VERSION"
elif [ -f "$script_dir/PREVIEW_VERSION" ]; then
  preview_version=$(sed -n '1p' "$script_dir/PREVIEW_VERSION")
  case "$preview_version" in ''|*[!A-Za-z0-9._-]*|*..*) fail 'invalid PREVIEW_VERSION' ;; esac
  release_base="https://github.com/$REPOSITORY/releases/download/$preview_version"
else
  release_base="https://github.com/$REPOSITORY/releases/latest/download"
fi

bootstrap_temp_root=${TMPDIR:-/tmp}
bootstrap_temp_root=${bootstrap_temp_root%/}
bootstrap_temp=$(mktemp -d "$bootstrap_temp_root/oneclick-bootstrap.XXXXXX")
trap cleanup_bootstrap_temp 0 1 2 15
curl --fail --location --silent --show-error --retry 3 \
  --output "$bootstrap_temp/checksums.txt" "$release_base/checksums.txt"
curl --fail --location --silent --show-error --retry 3 \
  --output "$bootstrap_temp/$asset_name" "$release_base/$asset_name"

expected_sha=$(awk -v name="$asset_name" '$2 == name || $2 == "*" name { print $1; exit }' "$bootstrap_temp/checksums.txt")
[ -n "$expected_sha" ] || fail "checksum entry missing for $asset_name"
actual_sha=$(sha256_file "$bootstrap_temp/$asset_name")
[ "$actual_sha" = "$expected_sha" ] || fail "SHA-256 mismatch for $asset_name"

mkdir -p "$bootstrap_temp/extracted"
tar -xzf "$bootstrap_temp/$asset_name" -C "$bootstrap_temp/extracted"
bundle_root="$bootstrap_temp/extracted/oneclick"
[ -x "$bundle_root/bin/oneclick" ] || fail 'release bundle does not contain bin/oneclick'
[ -f "$bundle_root/VERSION" ] || fail 'release bundle does not contain VERSION'
release_version=$(sed -n '1p' "$bundle_root/VERSION")
case "$release_version" in ''|*[!A-Za-z0-9._-]*|*..*) fail 'invalid VERSION in release bundle' ;; esac

data_home=${XDG_DATA_HOME:-"$HOME/.local/share"}
install_parent="$data_home/oneclickconfiguration/releases"
install_root="$install_parent/$release_version-$release_os-$release_arch"
mkdir -p "$install_parent"
if [ ! -x "$install_root/bin/oneclick" ]; then
  [ ! -e "$install_root" ] || fail "incomplete existing release directory: $install_root"
  mv "$bundle_root" "$install_root"
fi

trap - 0 1 2 15
cleanup_bootstrap_temp
printf 'bootstrap: verified release %s\n' "$release_version"
printf 'bootstrap: recovery executable %s\n' "$install_root/bin/oneclick"
exec "$install_root/bin/oneclick" --data-dir "$install_root" "$@"
