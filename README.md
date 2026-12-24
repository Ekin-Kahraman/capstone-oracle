# Capstone Oracle

**[Open the live demo](https://capstone-oracle-omega.vercel.app/)** · [View the contract on Sepolia Etherscan](https://sepolia.etherscan.io/address/0x09De01d6b44576386F3DEF7207478F268878e1c1)

Capstone Oracle records simulated prices for ETH/USD, BTC/USD and SOL/USD
in a Solidity contract. The live demo runs on Ethereum Sepolia. The local
setup uses Anvil.

The dashboard shows the latest contract prices, Kafka requests, Redis expiry
times and mined transactions. Anyone can browse. Submitting through the
dashboard requires the demo password. No browser wallet is needed.

![Capstone Oracle showing three prices, the request pipeline and two recent ETH/USD requests](docs/capstone-oracle.png)

## How a request works

```text
POST /oracle/request → Go API → Kafka → Go worker → OracleConsumer
                                         ↕
                                       Redis
```

The API and worker run in one Go process. Follow an `ETH/USD` request through it.

1. The [API](worker/cmd/worker/api.go) checks the pair and sends a job to the
   `price-requests` topic. It allows 10 requests per second per IP, with a burst of 20.
2. The [worker](worker/cmd/worker/main.go) reads the job from Kafka and checks
   Redis. If the pair was updated less than 60 seconds ago, it skips the write.
3. Otherwise the worker takes the simulated price of $3,500 and multiplies it
   by 100,000,000. The contract stores integers, so this keeps eight decimal places.
4. The [Go client](worker/internal/chain/client.go) signs and sends the transaction.
   The worker caches the price and logs the transaction hash.
5. [OracleConsumer](contracts/src/OracleConsumer.sol) checks the submitter and
   price, updates the latest entry, appends to the history and emits `PriceSubmitted`.

## Run locally

Start Docker with [Compose](https://docs.docker.com/compose/gettingstarted/)
and install [Foundry](https://getfoundry.sh/). Run these commands from the
project root. The [Git submodule](https://git-scm.com/docs/gitsubmodules)
provides the Solidity testing library.

```bash
git submodule update --init --recursive
./scripts/deploy-local.sh
```

The script starts Anvil, Redis and Kafka, deploys a fresh contract, writes its
address to `worker/.env` and starts the worker. Leave this terminal open for logs.
Use the default local test account. Keep personal wallet keys out of this demo.

### Open the dashboard

With the stack running, start the [monitor](monitor/README.md) from the project
root in a second terminal. It starts in read-only mode unless you set
`DEMO_PASSWORD` in its environment or in the ignored `monitor/.env.local` file.

```bash
./monitor/run-local.sh
```

In a third terminal, start the [dashboard](frontend/README.md) with Node.js 24.

```bash
cd frontend
npm ci
npm run dev
```

Open the URL printed by Vite. Click a pipeline stage to see what it does.
When ETH/USD is uncached, request it twice within 60 seconds. Compare
**Requests** with **On-chain**. Two jobs should produce one new transaction.
The browser keeps the last public snapshot if the monitor goes offline.

### Use the local API directly

Keep this development endpoint on your own machine. The
[hosting setup](hosting/README.md) exposes only the monitor.

In another terminal, request a price. The available pairs are `ETH/USD`,
`BTC/USD` and `SOL/USD`.

```bash
curl -i http://localhost:8080/oracle/request \
  -H 'Content-Type: application/json' \
  -d '{"pair":"ETH/USD"}'
```

`202 Accepted` means the API accepted the job. Wait for `submitted: pair=ETH/USD`
in the worker logs, then read the contract. Use the RPC URL printed by the script
if your Anvil port differs from the default below.

```bash
address=$(grep '^CONTRACT_ADDRESS=' worker/.env | cut -d= -f2)
cast call "$address" 'getLatestPrice(string)(int256,uint256)' 'ETH/USD' \
  --rpc-url http://127.0.0.1:8545
```

Expect `350000000000` and a Unix timestamp. Send the same request again within
60 seconds. The API accepts another job, but the cached price saves a second
transaction. The timestamp stays the same.

To stop the stack, press Ctrl+C in the first terminal and run `docker compose down`.
If you use the Compose command bundled with Colima, run `colima ssh -- docker compose down`.

## Tests

Keep Redis running on port 6379 for the cache test. It skips when Redis is
unavailable. Use the Go version in [worker/go.mod](worker/go.mod).

```bash
(cd contracts && forge test -vv)
(cd worker && go vet ./... && go test -v ./...)
(cd monitor && go vet ./... && go test -race ./...)
(cd frontend && npm ci && npm test && npm run build)
```

[CI](.github/workflows/ci.yml) runs on pull requests and pushes to `main`.
It runs the [Foundry tests](https://getfoundry.sh/forge/testing), reports coverage,
checks the Go module and runs the Go tests with Redis. Both jobs must pass before
the Docker image builds.

[Dashboard CI](.github/workflows/dashboard.yml) checks the monitor, frontend
and combined Docker image. See the [review guide](docs/review.md) for the
branch order, preview checks and review process.

## Design trade-offs

- **Kafka** lets the API return while the worker handles the transaction. The
  consumer commits a valid job after processing it. A restart before that commit
  can cause the same job to run again.
- **Redis** reduces repeated writes. Two workers could still read an empty cache
  at the same time and both submit a price.
- **Retries** give a failed submission up to five attempts. The worker currently
  caches the price as soon as it gets a transaction hash. A live service should
  check the receipt and handle duplicate submissions before marking an update complete.
