#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."

# Read only the local port and deployed address. This process never needs a wallet.
port=8545
if [[ -f .env ]]; then
    value=$(awk -F= '$1=="ANVIL_PORT"{print $2}' .env)
    port=${value:-8545}
fi
export RPC_URL="http://127.0.0.1:$port"
CONTRACT_ADDRESS=$(awk -F= '$1=="CONTRACT_ADDRESS"{print $2}' worker/.env)
export CONTRACT_ADDRESS
if [[ -f monitor/.env.local ]]; then
    DEMO_PASSWORD=$(awk -F= '$1=="DEMO_PASSWORD"{print substr($0,15)}' monitor/.env.local)
    export DEMO_PASSWORD
fi
cd monitor
exec go run .
