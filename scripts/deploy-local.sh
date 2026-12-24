#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."

compose=(docker compose)
if ! docker compose version >/dev/null 2>&1; then
    compose=(colima ssh -- docker compose)
fi
if [[ -f .env ]]; then
    compose+=(--env-file .env)
fi

echo "==> bringing up infra and waiting for health checks"
"${compose[@]}" up -d --wait --wait-timeout 120 anvil redis kafka
RPC_URL="http://$("${compose[@]}" port anvil 8545)"

# Use the first unlocked test account on the local Compose chain.
SENDER=0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266
echo "==> deploying contract on $RPC_URL"
DEPLOYED=$(
    cd contracts
    forge script script/Deploy.s.sol --rpc-url "$RPC_URL" \
        --sender "$SENDER" --unlocked --broadcast --color never |
        awk '/OracleConsumer deployed at:/ {print $NF}'
)
if [[ ! $DEPLOYED =~ ^0x[0-9a-fA-F]{40}$ ]] ||
    [[ $(cast call "$DEPLOYED" 'owner()(address)' --rpc-url "$RPC_URL") != "$SENDER" ]]; then
    echo "Could not verify the deployed OracleConsumer" >&2
    exit 1
fi

echo "==> deployed at $DEPLOYED"
if [[ -f worker/.env ]]; then
    backup=$(mktemp "${TMPDIR:-/tmp}/capstone-worker-env.XXXXXXXX")
    cp worker/.env "$backup"
    echo "==> previous worker settings saved in $backup"
    awk '!/^[[:space:]]*(export[[:space:]]+)?CONTRACT_ADDRESS[[:space:]]*=/' "$backup" > worker/.env
fi
echo "CONTRACT_ADDRESS=$DEPLOYED" >> worker/.env

echo "==> running worker"
export CONTRACT_ADDRESS="$DEPLOYED"
"${compose[@]}" --env-file worker/.env up --build worker
