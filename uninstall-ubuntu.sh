#!/usr/bin/env bash
# Removes only the executable installed by install-jiangshenge.sh.
set -euo pipefail

usage() { printf 'Usage: bash uninstall-ubuntu.sh [--dry-run]\n'; }
destination="${XDG_BIN_HOME:-$HOME/.local/bin}/genfuse-gateway"

case ${1:-} in
  --help|-h) usage; exit 0 ;;
  --dry-run) dry_run=1; shift ;;
  *) dry_run=0 ;;
esac
if (( $# )); then
  usage >&2
  exit 2
fi
if (( dry_run )); then
  printf 'Would remove only: %s\n' "$destination"
  exit 0
fi
if [[ ! -e "$destination" && ! -L "$destination" ]]; then
  printf 'Not installed: %s\n' "$destination"
  exit 0
fi
if [[ -d "$destination" && ! -L "$destination" ]]; then
  printf 'Refusing to remove a directory: %s\n' "$destination" >&2
  exit 1
fi
rm -- "$destination"
printf 'Removed: %s\n' "$destination"
