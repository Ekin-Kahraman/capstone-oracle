#!/bin/bash
set -eu

# Only the password-protected monitor gets a public HTTP route.
export PORT="${PORT:-8090}"
if [[ "$PORT" == 8080 ]]; then
    echo "Port 8080 belongs to the internal worker. Use 8090 for the monitor." >&2
    exit 1
fi
export LISTEN_HOST=0.0.0.0
export WORKER_URL=http://127.0.0.1:8080

# Match the local Compose topic setup before the consumer joins its group.
env -u PRIVATE_KEY -u DEMO_PASSWORD /app/monitor init-topic

# The worker signs transactions. The monitor checks the demo password.
env -u DEMO_PASSWORD /app/worker &
worker=$!
unset PRIVATE_KEY
/app/monitor &
monitor=$!

# Restart the whole service if either process exits.
trap 'kill -TERM "$worker" "$monitor" 2>/dev/null || true; wait' EXIT
trap 'exit 0' TERM INT
wait -n "$worker" "$monitor"
exit 1
