#!/bin/sh
set -eu
LC_ALL=C
export LC_ALL

project_dir=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
version=${1:-$(git -C "$project_dir" describe --always --dirty)}
output_dir=${2:-"$project_dir/dist"}
mkdir -p "$output_dir"

build_temp_root=${TMPDIR:-/tmp}
build_temp_root=${build_temp_root%/}
build_temp=$(mktemp -d "$build_temp_root/oneclick-release.XXXXXX")
cleanup_release_temp() {
  case "$build_temp" in
    "$build_temp_root"/oneclick-release.*) rm -rf -- "$build_temp" ;;
  esac
}
trap cleanup_release_temp 0 1 2 15

for target in linux-amd64 linux-arm64 macos-amd64 macos-arm64; do
  target_os=${target%-*}
  target_arch=${target#*-}
  go_os=$target_os
  [ "$target_os" = macos ] && go_os=darwin
  asset="oneclick-$target.tar.gz"
  [ ! -e "$output_dir/$asset" ] || { printf 'release asset already exists: %s\n' "$output_dir/$asset" >&2; exit 1; }

  package_parent="$build_temp/$target"
  package_root="$package_parent/oneclick"
  mkdir -p "$package_root/bin"
  cp -R "$project_dir/assets" "$project_dir/modules" "$project_dir/lib" "$project_dir/locks" "$package_root/"
  cp "$project_dir/README.md" "$package_root/README.md"
  cp "$project_dir/LICENSE" "$project_dir/THIRD_PARTY_NOTICES.md" "$package_root/"
  printf '%s\n' "$version" > "$package_root/VERSION"
  (cd "$project_dir" && CGO_ENABLED=0 GOOS="$go_os" GOARCH="$target_arch" \
    go build -trimpath -ldflags "-s -w -X main.version=$version" -o "$package_root/bin/oneclick" ./cmd/oneclick)
  tar -czf "$output_dir/$asset" -C "$package_parent" oneclick
done

checksums_file="$output_dir/checksums.txt"
[ ! -e "$checksums_file" ] || { printf 'checksum file already exists: %s\n' "$checksums_file" >&2; exit 1; }
for asset in "$output_dir"/oneclick-*.tar.gz; do
  if command -v sha256sum >/dev/null 2>&1; then
    asset_sha=$(sha256sum "$asset" | awk '{ print $1 }')
  else
    asset_sha=$(shasum -a 256 "$asset" | awk '{ print $1 }')
  fi
  printf '%s  %s\n' "$asset_sha" "$(basename "$asset")" >> "$checksums_file"
done
printf 'release assets written to %s\n' "$output_dir"
