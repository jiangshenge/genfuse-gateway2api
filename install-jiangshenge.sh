#!/usr/bin/env bash
# Installs a verified GenFuse Gateway Linux x86-64 release for the current user.
set -euo pipefail

usage() {
  printf 'Usage: bash install-jiangshenge.sh [--start] [--update-package-index] [archive] [checksum-file]\n'
}
update_index=0
start_web=0
while (( $# )); do
  case $1 in
    --start) start_web=1; shift ;;
    --update-package-index) update_index=1; shift ;;
    --help|-h) usage; exit 0 ;;
    --) shift; break ;;
    *) break ;;
  esac
done
if (( $# > 2 )) || [[ ${1:-} == -* ]]; then
  usage >&2
  exit 2
fi

if [[ $(uname -s) != Linux || $(uname -m) != x86_64 ]]; then
  printf 'This release requires Linux x86-64.\n' >&2
  exit 1
fi
if (( EUID == 0 )); then
  printf 'Run the installer as your normal user, without sudo.\n' >&2
  exit 1
fi
bundle_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
destination="${XDG_BIN_HOME:-$HOME/.local/bin}"
if (( $# == 0 )) && [[ -f $bundle_dir/unified-gateway ]]; then
  input="$bundle_dir/unified-gateway"
  checksums="$bundle_dir/BINARY-SHA256.txt"
  member=unified-gateway
  from_bundle=1
else
  input=${1:-./unified-gateway-ubuntu-x86_64.tar.gz}
  checksums=${2:-$(dirname -- "$input")/SHA256SUMS.txt}
  member=$(basename -- "$input")
  from_bundle=0
fi
if [[ ! -r $input || ! -r $checksums ]]; then
  printf 'Extract the entire Ubuntu package, then run its install-jiangshenge.sh. Missing: %s or %s\n' "$input" "$checksums" >&2
  exit 1
fi
expected=$(awk -v name="$member" '$2 == name || $2 == "*" name { print $1; exit }' "$checksums")
actual=$(sha256sum < "$input")
if [[ ! $expected =~ ^[0-9a-fA-F]{64}$ || ${actual%% *} != "${expected,,}" ]]; then
  printf 'SHA-256 verification failed for %s. Download a fresh package from GitHub Releases.\n' "$member" >&2
  exit 1
fi
# Update only the package index, and only when explicitly requested.
if (( update_index )); then
  if ! command -v apt-get >/dev/null; then
    printf 'apt-get is unavailable; omit --update-package-index on other distributions.\n' >&2
    exit 1
  fi
  sudo -- apt-get update
fi

mkdir -p -- "$destination"
temporary=$(mktemp -- "$destination/.genfuse.XXXXXXXX")
trap 'rm -f -- "$temporary"' EXIT
if (( from_bundle )); then
  cat -- "$input" > "$temporary"
else
  case "$member" in
    GenFuse-*-Ubuntu-x64.tar.gz) tar -xOzf "$input" -- unified-gateway > "$temporary" ;;
    *) tar -xOzf "$input" -- ubuntu-x86_64/unified-gateway > "$temporary" ;;
  esac
fi
test -s "$temporary"
chmod 0755 "$temporary"
mv -fT -- "$temporary" "$destination/genfuse-gateway"
printf 'Installed: %s/genfuse-gateway\n' "$destination"
if (( start_web )); then
  exec "$destination/genfuse-gateway" --web
fi
printf 'Start: %q --web\n' "$destination/genfuse-gateway"
printf 'Then open: http://127.0.0.1:8787/\n'
