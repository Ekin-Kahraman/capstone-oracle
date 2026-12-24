# Ethereum Price Oracle hosting plan

The Docker image runs the existing Go worker and the monitor together. Kafka
and Redis run separately. This is a single-instance testnet demo. The local
stack still uses the original [Compose file](../docker-compose.yml).

## Railway

Use one isolated project. Only the monitor should have a public HTTPS route.

| Service | Source | Network |
| --- | --- | --- |
| `kafka` | `apache/kafka:4.1.2` with the settings in [kafka.env](kafka.env) | Private, port 9092 |
| `redis` | `redis:7-alpine` | Private, port 6379 |
| `capstone-oracle` | Repository root with config path `/hosting/railway.toml` | Public HTTPS to port 8090 only |

The original worker connects to Redis by address alone. Keep both data services
and the worker's unauthenticated port 8080 off the public internet. Only run
trusted services inside this project.

Set these variables on the combined service.

```text
PORT=8090
KAFKA_BROKERS=kafka.railway.internal:9092
REDIS_ADDR=redis.railway.internal:6379
```

Set `RPC_URL`, `CONTRACT_ADDRESS`, `PRIVATE_KEY` and `DEMO_PASSWORD` in the
service's settings. Use a dedicated Sepolia signer authorised by the deployed
contract. Verify chain ID 11155111 and the address before enabling writes.
Keep credentials out of Git, image layers, screenshots and client-side variables.

[start.sh](start.sh) waits for the Kafka topic to have a leader before starting
the consumer. Only the worker gets the signing key. Only the monitor gets the
demo password. The service exits if either process stops. Check `/health` for
the monitor process and `/api/snapshot` for the data and worker assignment.

The [Railway Free plan](https://docs.railway.com/pricing/free-plan) has a
monthly usage allowance. Kafka polling can keep services awake. Check actual
usage before promising uptime. A single broker has no replica. Without a
persistent volume, replacing the broker can lose jobs and committed offsets.
Contract history is stored separately on Ethereum.

## Vercel

Use `frontend` as the root, Vite as the framework and Node.js 24. Set
`MONITOR_URL` to the monitor's HTTPS origin on the server. Leave
`ENABLE_SUBMISSIONS` unset in previews. Set it to `true` only in production
once the testnet checks pass. The two [server routes](../frontend/api) keep
preview requests read-only and forward production password checks to Go.

## Check the deployment

1. Confirm the website shows Sepolia and the expected contract address. A
   preview should show the data with submissions disabled.
2. On the approved production demo, check that a wrong password fails. Send
   one request for an uncached pair with the correct password.
3. Check for a committed Kafka job, a Redis expiry time and a mined contract
   event. Follow the transaction link to Sepolia Etherscan.
4. Repeat the pair within a minute. There should be two processed jobs and
   only one new contract entry.
