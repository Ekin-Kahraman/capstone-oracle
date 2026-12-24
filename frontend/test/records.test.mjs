import { test } from 'node:test'
import assert from 'node:assert/strict'
import { latestRecords, processed, updateCount } from '../src/oracle.ts'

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
