#!/usr/bin/env bash
# Installs a verified GenFuse Gateway Linux x86-64 release for the current user.
set -euo pipefail

usage() {
  printf 'Usage: bash install-ubuntu.sh [--update-package-index] [archive] [checksum-file]\n'
}
update_index=0
case ${1:-} in
  --update-package-index) update_index=1; shift ;;
  --help|-h) usage; exit 0 ;;
esac
if (( $# > 2 )) || [[ ${1:-} == -* ]]; then
  usage >&2
  exit 2
fi

if [[ $(uname -s) != Linux || $(uname -m) != x86_64 ]]; then
  printf 'This release requires Linux x86-64.\n' >&2
  exit 1
fi
archive_name=unified-gateway-ubuntu-x86_64.tar.gz
archive=${1:-./$archive_name}
checksums=${2:-$(dirname -- "$archive")/SHA256SUMS.txt}
destination="${XDG_BIN_HOME:-$HOME/.local/bin}"
expected=$(awk -v name="$archive_name" '$2 == name { print $1; exit }' "$checksums")
if [[ ! $expected =~ ^[0-9a-fA-F]{64}$ ]]; then
  printf 'No valid SHA-256 entry for %s.\n' "$archive_name" >&2
  exit 1
fi
actual=$(sha256sum < "$archive")
if [[ ${actual%% *} != "${expected,,}" ]]; then
  printf 'Checksum verification failed.\n' >&2
  exit 1
fi
# Update only the package index, and only when explicitly requested.
if (( update_index )); then
  if ! command -v apt-get >/dev/null; then
    printf 'apt-get is unavailable; omit --update-package-index on other distributions.\n' >&2
    exit 1
  fi
  if (( EUID == 0 )); then
    apt-get update
  else
    sudo -- apt-get update
  fi
fi

mkdir -p -- "$destination"
temporary=$(mktemp -- "$destination/.genfuse.XXXXXXXX")
trap 'rm -f -- "$temporary"' EXIT
tar -xOzf "$archive" -- ubuntu-x86_64/unified-gateway > "$temporary"
test -s "$temporary"
chmod 0755 "$temporary"
mv -fT -- "$temporary" "$destination/genfuse-gateway"
printf 'Installed: %s/genfuse-gateway\n' "$destination"
printf 'Configure GATEWAY_KEY and your authorized upstreams before running it.\n'
