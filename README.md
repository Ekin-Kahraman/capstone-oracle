# Ethereum Price Oracle

**[Open the live demo](https://capstone-oracle-omega.vercel.app/)**

Ethereum Price Oracle is a Go service that writes simulated ETH/USD, BTC/USD and
SOL/USD prices to a Solidity contract on Ethereum Sepolia. Browse without
a wallet or use the demo password to request an update.

**Two requests, one transaction.** In a local test, the worker processed two
ETH/USD requests five seconds apart. It wrote the first price to the contract
and used Redis to skip the second write.

![Ethereum Price Oracle dashboard showing the five pipeline stages and the selected request](docs/ethereum-price-oracle.png)

## Follow a request

The [React and TypeScript dashboard](frontend/README.md) runs on Vercel.
Railway hosts the Go monitor and worker together, with Kafka and Redis
as private services.

| Step | What happens for ETH/USD |
| --- | --- |
| 1. [Monitor](monitor/server.go) | Checks the password and rate limits before forwarding the pair to the private API. |
| 2. [Go API](worker/cmd/worker/api.go) | Validates the pair, publishes a job to Kafka and returns `202 Accepted` with a request ID. |
| 3. [Worker](worker/cmd/worker/main.go) | Reads the job from Kafka. If the Redis entry is under 60 seconds old, processing ends here. |
| 4. [Chain client](worker/internal/chain/client.go) | Signs and sends a transaction with the sample price of $3,500, stored as `350000000000` to preserve eight decimal places. |
| 5. [OracleConsumer](contracts/src/OracleConsumer.sol) | Validates the sender and price, updates the price history and emits `PriceSubmitted`. |

## What the dashboard verifies

- **Processed** means the worker committed the Kafka offset. This includes cache hits.
- **Mined** means the [monitor](monitor/observer.go) found a `PriceSubmitted`
  event. The **On-chain** tab covers the latest ten Sepolia blocks.
- **Price feeds** show the latest contract values. Since sample prices are fixed,
  check the timestamp and **Smart contract → View contract details and history**
  to see new writes.

The dashboard lists requests and transactions separately because contract
events omit the Kafka request ID. Offline, it shows the last saved snapshot
and reconnects automatically.

## Design trade-offs

- **Delivery.** The API responds once Kafka accepts the job. If the worker
  stops after sending a transaction but before committing the offset, Kafka
  can deliver the same job again. The [retry policy](worker/internal/retry/retry.go)
  allows five attempts in total, so a lost response can lead to a duplicate write.
- **Confirmation.** The worker caches the price when it receives a transaction
  hash. If that transaction fails, Redis may prevent a fresh write for up to
  a minute. Checking the receipt before caching would close this gap.

## Run locally

Use Docker with [Compose](https://docs.docker.com/compose/gettingstarted/),
[Foundry](https://getfoundry.sh/), [Go 1.27.5](worker/go.mod) and Node.js 24.
Start each terminal in the repository root.

**1. Start the stack.** The script deploys to Anvil with a local test account,
saves the address in `worker/.env` and starts the worker.

```bash
git submodule update --init --recursive
./scripts/deploy-local.sh
```

**2. Start the monitor.** Set [`DEMO_PASSWORD`](monitor/README.md) first to enable
dashboard submissions. Otherwise the dashboard is read-only.

```bash
./monitor/run-local.sh
```

**3. Start the dashboard** and open the URL printed by Vite.

```bash
cd frontend
npm ci
npm run dev
```

<details>
<summary>Reproduce the cache test with the local API</summary>

Once ETH/USD is uncached, send this request twice within 60 seconds. Wait for
the first submission in the worker logs before sending the second.

```bash
curl -i http://localhost:8080/oracle/request \
  -H 'Content-Type: application/json' \
  -d '{"pair":"ETH/USD"}'
```

After each request, read the contract using the Anvil port printed by the script.

```bash
address=$(grep '^CONTRACT_ADDRESS=' worker/.env | cut -d= -f2)
cast call "$address" 'getLatestPrice(string)(int256,uint256)' 'ETH/USD' \
  --rpc-url http://127.0.0.1:8545
```

Expect the same price and timestamp on both reads. Compare **Requests** and
**On-chain** for two jobs and one new entry. Keep port 8080 local. The
[hosted setup](hosting/README.md) exposes only the monitor.

</details>

Stop the running commands with Ctrl+C, then run `docker compose down`.
For Colima's bundled Compose, use `colima ssh -- docker compose down`.

## Tests

Keep Redis running on port 6379. The cache test skips if Redis is unavailable.

```bash
(cd contracts && forge test -vv)
(cd worker && go vet ./... && go test -v ./...)
(cd monitor && go vet ./... && go test -race ./...)
(cd frontend && npm ci && npm test && npm run build)
```

GitHub Actions tests the [contract and worker](.github/workflows/ci.yml)
and [dashboard and monitor](.github/workflows/dashboard.yml), then builds the
Docker images on pull requests and pushes to `main`.
