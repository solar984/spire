#!/bin/bash
# Provision the instance config before starting Spire. Run as the instance owner.
set -euo pipefail
umask 077

fail() {
    printf 'init-spire-config: %s\n' "$*" >&2
    exit 1
}

(( $# <= 1 )) || fail "Usage: $0 [spire-directory]"
dir=${1:-"$HOME/spire"}
config="$dir/spire_config.json"
mkdir -p -- "$dir"
exec 9<"$dir"
flock 9

[[ ! -L "$config" && ( ! -e "$config" || -f "$config" ) ]] || fail "Expected a regular file at $config"
source_file="$(dirname -- "${BASH_SOURCE[0]}")/../spire_config.example.json"
if [[ -f "$config" ]]; then
    source_file=$config
    # Preserve a provisioned key. Only a missing or empty key requests generation.
    state=$(jq -sr '
        if length != 1 or (.[0] | type) != "object" then "invalid"
        else .[0] |
            if (has("encryption_key") | not) or .encryption_key == "" then "empty"
            elif (.encryption_key | type) != "string" then "invalid"
            elif (.encryption_key | length == 64 and (test("[^0-9a-fA-F]") | not)) then "ready"
            else "invalid" end
        end' "$config") || fail "Cannot read $config"
    case "$state" in
        ready) chmod 0600 -- "$config"; exit 0 ;;
        empty) ;;
        *) fail "Invalid config or encryption_key in $config; existing file preserved" ;;
    esac
fi

# Pass the new key through a pipe and publish the completed private file atomically.
tmp=$(mktemp -- "$dir/.spire_config.XXXXXXXX")
trap 'rm -f -- "$tmp"' EXIT
openssl rand -hex 32 | jq -R --slurpfile config "$source_file" \
    '$config[0] + {encryption_key: .}' > "$tmp"
mv -T -- "$tmp" "$config"
printf 'Provisioned %s\n' "$config"
