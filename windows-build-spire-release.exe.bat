@echo off
rem Cross-compile using the local sr-stack builder and this checkout.
docker run --rm --pull=never --network none -e GOOS=windows -v "%~dp0.:/home/eqemu/code/spire" sr-stack/spire-builder:trixie ./scripts/build-release.sh
