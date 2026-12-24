# Ethereum Price Oracle monitor

The monitor exposes a public snapshot and checks the demo password before forwarding a request. It never needs a wallet or a signing key.

## Local setup

Start the original stack with `./scripts/deploy-local.sh`. From another terminal in the project root, start the monitor.

```bash
./monitor/run-local.sh
```

The script reads the local Anvil port and contract address. It listens on `127.0.0.1:8090` by default. To enable submissions, set `DEMO_PASSWORD` in the server environment or generate a local password once before starting the monitor.

```bash
(umask 077; set -C; printf 'DEMO_PASSWORD=%s\n' "$(openssl rand -hex 12)" > monitor/.env.local)
```

Keep this ignored file private. Enter the password when the dashboard prompts for it. With no password configured, requests are disabled.

## How it works

- `GET /api/snapshot` reads the three prices at one block, recent contract events, Redis key lifetimes and up to 20 jobs from the single Kafka partition. The monitor checks the worker group's committed offset without joining the group. Readings are shared for up to four seconds.
- `POST /api/request` requires the demo password in a bearer header. It forwards only the selected pair to the Go API. There are six attempts per peer address initially, with one restored every ten seconds. A second limit allows three initial submissions across this instance, then one more every ten seconds.
- `GET /health` checks that the process is responding. The snapshot returns 503 if a dependency is unreachable. A worker count of zero also disables submissions.

A committed job can represent a cache hit or a submission. The existing contract doesn't store Kafka IDs, so the dashboard shows jobs and mined transactions separately. Contract logs cover the latest 500 local blocks or 10 Sepolia blocks. Older prices still appear in the contract's per-pair counts.

## Hosting boundary

Expose only the monitor over HTTPS. Keep the worker, Kafka and Redis on a private network. The original worker has a direct submission endpoint which must stay private. Use the same chain and contract for both processes.

The binary reads `RPC_URL`, `CONTRACT_ADDRESS`, `WORKER_URL`, `KAFKA_BROKERS`, `KAFKA_TOPIC`, `KAFKA_GROUP_ID`, `REDIS_ADDR`, `REDIS_PASSWORD`, `DEMO_PASSWORD`, `LISTEN_HOST` and `PORT`. Only the worker receives `PRIVATE_KEY`. When behind a proxy, visitors can share the same IP limit. The server uses the connection address and ignores client-supplied forwarding headers.
