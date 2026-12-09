#!/usr/bin/env bash
# NeoAgent installer: downloads the neoagent binary for this computer from the
# latest GitHub release and runs `neoagent install`. Existing data, including a
# Node.js installation's, is backed up and kept. The steps live in the shared
# NeoLabs installer; this only names the app.
# Usage: bash <(curl -fsSL https://raw.githubusercontent.com/NeoLabs-Systems/NeoAgent/main/install.sh)
# Arguments run instead of `neoagent install`, e.g. `connect <server> <code>`
# on a machine that only joins another server as a device.

set -euo pipefail

export APP_NAME=NeoAgent
export APP_CMD=neoagent
export APP_REPO=NeoLabs-Systems/NeoAgent
export APP_ENV=NEOAGENT
export APP_DATA=data/neoagent.db
export APP_TARGETS="macos-x64 macos-arm64 linux-x64"

SHARED="https://raw.githubusercontent.com/NeoLabs-Systems/neolabs-go/e53f5fc2b550a6ba5fc3e9333badd8d85921acfb/scripts/install-cli.sh"
if ! INSTALLER="$(curl -fsSL "$SHARED")" || [[ -z "$INSTALLER" ]]; then
  echo "Could not download the installer. Check the network and try again." >&2
  exit 1
fi
exec bash -c "$INSTALLER" neoagent-install "$@"
