#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
umask 077
mkdir -p .data
if [[ ! -s .data/operator-token ]]; then
  openssl rand -hex 32 > .data/operator-token
fi
export LEVIATHAN_OPERATOR_TOKEN
LEVIATHAN_OPERATOR_TOKEN="$(cat .data/operator-token)"
echo 'Local token is in .data/operator-token (never committed).'
echo 'Paste it into the dashboard. On macOS: pbcopy < .data/operator-token'
make build
exec ./bin/leviathan
