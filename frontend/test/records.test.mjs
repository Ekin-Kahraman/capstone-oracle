import { test } from 'node:test'
import assert from 'node:assert/strict'
import { latestRecords, processed, requestProgress, updateCount } from '../src/oracle.ts'

test('record list excludes unwritten pairs and keeps the original feed order intact', () => {
  const eth = { pair: 'ETH/USD', count: 2, timestamp: 100 }
  const btc = { pair: 'BTC/USD', count: 1, timestamp: 110 }
  const sol = { pair: 'SOL/USD', count: 0, timestamp: 0 }
  const prices = [eth, sol, btc]

  assert.deepEqual(latestRecords(prices), [btc, eth])
  assert.deepEqual(prices, [eth, sol, btc])
  assert.deepEqual(latestRecords([sol]), [])
})

test('the committed offset points to the next job, including at offset zero', () => {
  const first = { offset: 0 }
  const second = { offset: 1 }
  assert.equal(processed(first, { committed: 0 }), false)
  assert.equal(processed(first, { committed: 1 }), true)
  assert.equal(processed(second, { committed: 1 }), false)
  assert.equal(processed(second, { committed: 2 }), true)
})

test('price cards distinguish the first write from zero or multiple writes', () => {
  assert.equal(updateCount(0), '0 on-chain updates')
  assert.equal(updateCount(1), '1 on-chain update')
  assert.equal(updateCount(2), '2 on-chain updates')
})

test('the pipeline follows the selected ID even if another job has the same pair', () => {
  const request = { id: 'selected', pair: 'ETH/USD', beforeCount: 1 }
  const other = { id: 'other', pair: 'ETH/USD', offset: 2 }
  const queue = { jobs: [other], committed: 3 }
  const data = { queue, prices: [{ pair: 'ETH/USD', count: 1, cacheSeconds: 40 }] }

  assert.equal(requestProgress(data, request).job, undefined)
  assert.equal(requestProgress(data, request).done, false)
  queue.jobs.unshift({ ...request, offset: 3 })
  assert.equal(requestProgress(data, request).done, false)
  queue.committed = 4
  assert.equal(requestProgress(data, request).done, true)
  assert.equal(requestProgress(data, request).newRecord, false)
})

test('only a higher count for the selected pair signals a new contract record', () => {
  const request = { id: 'selected', pair: 'SOL/USD', beforeCount: 0 }
  const sol = { pair: 'SOL/USD', count: 0 }
  const data = { queue: { jobs: [], committed: 0 }, prices: [{ pair: 'ETH/USD', count: 9 }, sol] }

  assert.equal(requestProgress(data, request).newRecord, false)
  sol.count = 1
  assert.equal(requestProgress(data, request).newRecord, true)
  assert.equal(requestProgress(data, request).done, false)
  assert.equal(requestProgress(data, { id: 'older', pair: 'SOL/USD' }).newRecord, false)
})
