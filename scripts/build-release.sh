#!/bin/bash
# Run in the sr-stack Spire builder with a writable source checkout.
set -euo pipefail
cd -- "$(dirname -- "$0")/.."
export GOTOOLCHAIN=local GOPROXY=off CGO_ENABLED=0

./scripts/install-frontend-deps.sh
npm --prefix frontend run build
packr clean
packr --compress
mkdir -p bin
go build -mod=vendor -trimpath -o "bin/spire$(go env GOEXE)" .
