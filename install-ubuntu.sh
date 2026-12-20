#!/usr/bin/env bash
# Backward-compatible entry point for earlier source-based automation.
set -euo pipefail
here=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
exec bash "$here/install-jiangshenge.sh" "$@"
