#!/bin/bash
# Populate npm's cache from this checkout, then install exactly the locked tree.
set -euo pipefail
cd -- "$(dirname -- "$0")/.."
export npm_config_offline=true npm_config_update_notifier=false
find deps/npm -type f -name '*.tgz' -print0 | xargs -0 -r -n 64 npm cache add --offline
cd frontend
npm ci --offline --legacy-peer-deps --include=dev --no-audit --no-fund
