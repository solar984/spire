#!/bin/bash
# Pack source: https://github.com/EQEmuTools/eq-asset-preview/releases/tag/v1.0.2
# Install the local preview pack once, as the instance owner.
set -euo pipefail
(( $# <= 1 )) || { echo "Usage: $0 [spire-directory]" >&2; exit 2; }
pack=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../preview-assets" && pwd)
cd -- "${1:-$HOME/spire}"
dest=$(jq -er '.preview_assets_dir // "" | strings' spire_config.json)
dest=${dest:-preview-assets}
if [[ -n ${SPIRE_ASSETS_ROOT:-} ]]; then
    root=$(realpath -e -- "$SPIRE_ASSETS_ROOT")
    resolved=$(realpath -m -- "$dest")
    [[ $resolved == "$root" || $resolved == "$root/"* ]] || {
        echo "The configured preview directory must be under $root in this container." >&2
        exit 1
    }
fi
mkdir -p -- "$dest"
exec 9<"$dest"
flock 9
if [[ -e $dest/assets || -L $dest/assets ]]; then
    [[ -r $dest/assets/sprites/item-icons.css ]] || {
        echo "Existing preview directory at $dest/assets is incomplete. Move it aside before installing." >&2
        exit 1
    }
    echo "Keeping the installed preview assets at $dest/assets."
    exit 0
fi
stage=$(mktemp -d -- "$dest/.install-XXXXXXXX")
trap 'rm -rf -- "$stage"' EXIT
cp -R -- "$pack/assets" "$stage/assets"
mv -T -- "$stage/assets" "$dest/assets"
echo "Installed preview assets at $dest/assets."
