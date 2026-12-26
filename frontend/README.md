# Ethereum Price Oracle dashboard

This is a React and TypeScript interface for the [Go monitor](../monitor/README.md). It uses three real sources of information. The worker supplies simulated prices, Kafka records the requests, and the contract records mined updates. Redis shows how long each cached pair has left.

## Run locally

Run the existing stack and the monitor first. From this directory, use Node.js 24 and npm.

```bash
npm ci
npm run dev
```

Open the local URL printed by Vite. The development server forwards `/api` to the monitor at `127.0.0.1:8090`. No wallet or password is needed to browse.

## Try it

1. Select a row in **Recent requests**. The diagram and timeline follow that request ID. The dashboard starts with the latest request.
2. Select **Play walkthrough** to explore the five stages without a password. This highlights each component in turn. Only the monitor changes the recorded status.
3. To try a new request, select **Request price**, choose ETH/USD and enter the demo password. Once the API accepts it, the dashboard follows the new ID automatically.
4. Request ETH/USD again within 60 seconds. Compare **Requests** with **On-chain**. Redis can save a second transaction.

The monitor shows up to 20 events from the latest 10 Sepolia blocks or 500 local blocks. When there are no recent events, **On-chain** shows the latest stored price and update count for each recorded pair.

The Kafka timestamp and offset belong to the request. Redis and the contract report the current state of the pair. **New** means the contract update count increased since submission, even if the sample price stayed fixed. The event has no request ID, so another request for the same pair could have caused the write.

**Contract** opens Sepolia Etherscan in a new tab. On Sepolia it goes straight to the deployed address. On Anvil it opens the explorer homepage because the contract only exists locally. To see its address and history in the dashboard, select **Smart contract** in the pipeline, then **View contract details and history**.

## Offline behaviour

The browser saves its last successful public snapshot. If the monitor stops responding, the dashboard disables requests, shows the time of that snapshot and automatically retries. On a first visit without saved data it shows a waiting message. The password is never saved by the app.

## Source map

- [oracle.ts](src/oracle.ts) fetches data, handles reconnection and submits a single request.
- [main.tsx](src/main.tsx) displays feeds and the contract.
- [Pipeline.tsx](src/Pipeline.tsx) shows the selected request and plays the guided walkthrough.
- [Activity.tsx](src/Activity.tsx) shows job offsets and transaction hashes.
- [Modal.tsx](src/Modal.tsx) handles the password form.
- [Records.tsx](src/Records.tsx) displays price records and request progress.

Run `npm run build` to type-check and build the production bundle.
