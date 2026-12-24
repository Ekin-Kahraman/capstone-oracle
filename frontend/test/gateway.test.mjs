import { test } from 'node:test'
import assert from 'node:assert/strict'
import { GET } from '../api/snapshot.ts'
import { POST } from '../api/request.ts'

process.env.MONITOR_URL = 'https://monitor.example.invalid'
process.env.ENABLE_SUBMISSIONS = 'true'

function makeRequest() {
  return new Request('https://demo.example.invalid/api/request', {
    method: 'POST',
    body: JSON.stringify({ pair: 'ETH/USD' }),
    headers: { Authorization: 'Bearer placeholder', Cookie: 'example=private' },
  })
}

test('preview can display the snapshot but cannot submit', async (t) => {
  process.env.VERCEL_ENV = 'preview'
  const upstream = t.mock.method(globalThis, 'fetch', async () => Response.json({ writable: true }))
  assert.equal((await (await GET()).json()).writable, false)
  assert.equal((await POST(makeRequest())).status, 403)
  assert.equal(upstream.mock.callCount(), 1)
})

test('production passes the bearer header to the monitor and leaves cookies behind', async (t) => {
  process.env.VERCEL_ENV = 'production'
  t.mock.method(globalThis, 'fetch', async (url, options) => {
    assert.equal(url.href, 'https://monitor.example.invalid/api/request')
    assert.equal(options.headers.Authorization, 'Bearer placeholder')
    assert.equal(options.headers.Cookie, undefined)
    assert.equal(options.redirect, 'error')
    return new Response(null, { status: 401 })
  })
  assert.equal((await POST(makeRequest())).status, 401)
})

test('offline monitor fails closed', async (t) => {
  process.env.VERCEL_ENV = 'production'
  t.mock.method(globalThis, 'fetch', async () => {
    throw new Error('offline')
  })
  assert.equal((await GET()).status, 503)
  assert.equal((await POST(makeRequest())).status, 503)
})
