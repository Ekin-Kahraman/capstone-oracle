# Reviewing Ethereum Price Oracle

Each branch starts from the one above it. The first comparison starts at
`main`, which holds the original working project. The `demo` branch shows the
complete application while the changes below are reviewed individually.

## 1. Show pipeline state and protect submissions

`feat/oracle-monitor` into `main`

Read Kafka offsets, Redis expiry times and contract events without joining the
consumer group. Check the password and rate limits in a separate Go service.
The original worker stays private in the hosted setup.

Run `go test -race ./...` in `monitor`. Check that a bad password never reaches
the worker and that a missing password makes the monitor read-only.

## 2. Make the oracle visible in the browser

`feat/oracle-dashboard` into `feat/oracle-monitor`

Show real contract readings and separate request and transaction histories.
Visitors can inspect each stage and request a simulated price without a wallet.

Build the [frontend](../frontend/README.md). On desktop and mobile, choose an
uncached pair and submit twice within a minute. Check that both jobs finish and
only one event appears. Stop the local monitor and confirm the saved data
remains visible. Restart it and confirm the page reconnects automatically.

## 3. Fit the demo into three backend services

`feat/hosted-demo` into `feat/oracle-dashboard`

Run the worker and monitor in one image with separate Kafka and Redis services.
Create the topic before the worker joins its group. Add the Vercel routes that
make previews read-only.

Run `npm test` in `frontend`. Build the [image](../hosting/Dockerfile) from the
repository root. With an empty test broker, check the first request completes,
restart the combined service and check the committed offset survives. Verify
only port 8090 is published for the combined service.

## 4. Check the dashboard and image on pull requests

`ci/review-workflow` into `feat/hosted-demo`

Add monitor tests, frontend tests, a production build and a Docker build to
the existing checks. Include a [pull request template](../.github/pull_request_template.md)
and a [local demo guide](../README.md). Run `actionlint` from the repository
root and compare the CI steps with the local checks.

## 5. Open the Sepolia contract on Etherscan

`feat/contract-etherscan` into `ci/review-workflow`

Use the monitor's chain ID and contract address to choose the destination.
On Sepolia, click **Contract** and check that a new tab opens the exact
address on Etherscan. On Anvil, the same tab should open the Sepolia explorer
homepage. Check the local address and history through the **Smart contract**
stage of the pipeline.

## Before merging

1. Review each diff against its parent. Once enabled, request a
   [Codex review](https://developers.openai.com/codex/integrations/github/)
   with `@codex review`. Verify each suggestion against the code.
2. After hosting is approved, attach a read-only
   [Vercel preview](https://vercel.com/docs/deployments/environments) of the
   integrated dashboard to the UI and hosting reviews. The first two branches
   can run locally without the Vercel routes. Keep secrets out of preview builds.
3. Check the latest CI run and test the preview before approving changes.
   Merge in order using merge commits. Retarget the next open pull request to
   `main` after its parent lands and recheck the diff. Avoid rewriting history.
4. If a release needs to be undone, revert the relevant merge in a new pull
   request. Reverting the code cannot undo a mined transaction.
