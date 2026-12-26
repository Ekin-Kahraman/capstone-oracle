import { useEffect, useState } from 'react'

export interface Price {
  pair: string
  value: string
  timestamp: number
  count: number
  cacheSeconds: number
}
export interface Job {
  id: string
  pair: string
  offset: number
  timestamp: number
}
export interface ChainEvent {
  pair: string
  value: string
  timestamp: number
  block: number
  tx: string
  submitter: string
}
export interface Snapshot {
  updated: number
  chainId: number
  block: number
  contract: string
  writable: boolean
  prices: Price[]
  events: ChainEvent[]
  queue: {
    topic: string
    group: string
    workers: number
    end: number
    committed: number
    jobs: Job[]
  }
}

export const sepoliaExplorer = 'https://sepolia.etherscan.io'

export function updateCount(count: number) {
  return count.toLocaleString('en-GB') + (count === 1 ? ' on-chain update' : ' on-chain updates')
}

// Kafka stores the next offset to consume, so the job at that offset is still queued.
export function processed(job: Job, queue: Snapshot['queue']) {
  return job.offset < queue.committed
}

export type TrackedRequest = Pick<Job, 'id' | 'pair'> & { beforeCount?: number }

// The queue identifies a request. Redis and the contract only identify a pair.
export function requestProgress(data: Snapshot, request: TrackedRequest) {
  const job = data.queue.jobs.find((item) => item.id === request.id)
  const price = data.prices.find((item) => item.pair === request.pair)
  const done = !!job && processed(job, data.queue)
  const newRecord = !!price && request.beforeCount !== undefined && price.count > request.beforeCount
  return { request, job, done, price, newRecord }
}

export type Progress = ReturnType<typeof requestProgress>

// The monitor only returns recent events. Older prices still exist in contract storage.
export function latestRecords(prices: Price[]) {
  return prices.filter((price) => price.count > 0).sort((a, b) => b.timestamp - a.timestamp)
}

const cacheKey = 'capstone-oracle.snapshot.v1'
function lastReading(): Snapshot | null {
  try {
    const saved = JSON.parse(localStorage.getItem(cacheKey) || 'null')
    if (saved?.queue?.jobs && saved.prices && saved.events) return saved
  } catch {
    /* A private browser session may have storage disabled. */
  }
  return null
}

export function useOracle() {
  const [data, setData] = useState(lastReading)
  const [status, setStatus] = useState<'connecting' | 'live' | 'offline'>('connecting')
  const [refresh, setRefresh] = useState(0)
  const [loading, setLoading] = useState(false)

  useEffect(() => {
    let active = true
    let timer: number
    const controller = new AbortController()

    async function read() {
      setLoading(true)
      try {
        const result = await fetch('/api/snapshot', {
          signal: AbortSignal.any([controller.signal, AbortSignal.timeout(13000)]),
          cache: 'no-store',
        })
        if (!result.ok) throw new Error('Snapshot unavailable')
        const next: Snapshot = await result.json()
        if (!active) return
        setData(next)
        setStatus('live')
        try {
          localStorage.setItem(cacheKey, JSON.stringify({ ...next, writable: false }))
        } catch {
          /* Keep the current snapshot in memory. */
        }
      } catch {
        if (active) setStatus('offline')
      } finally {
        if (active) {
          setLoading(false)
          timer = window.setTimeout(read, document.hidden ? 30000 : 6000)
        }
      }
    }

    function reconnect() {
      setRefresh((current) => current + 1)
    }
    function offline() {
      setStatus('offline')
    }
    read()
    window.addEventListener('online', reconnect)
    window.addEventListener('offline', offline)
    return () => {
      active = false
      controller.abort()
      window.clearTimeout(timer)
      window.removeEventListener('online', reconnect)
      window.removeEventListener('offline', offline)
    }
  }, [refresh])

  return { data, status, loading, reload: () => setRefresh((current) => current + 1) }
}

export async function requestPrice(pair: string, password: string): Promise<string> {
  const response = await fetch('/api/request', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', Authorization: 'Bearer ' + password },
    body: JSON.stringify({ pair }),
    signal: AbortSignal.timeout(16000),
  })
  if (response.status === 401) throw new Error('Incorrect demo password. Try again.')
  if (response.status === 429) throw new Error('Rate limit reached. Wait a moment before retrying.')
  if (!response.ok) throw new Error('The worker is unavailable. Check activity before trying again.')
  return (await response.json()).id
}

export function dollars(value: string) {
  return (Number(value) / 1e8).toLocaleString('en-US', { style: 'currency', currency: 'USD' })
}
export function shortId(value: string) {
  if (value.length < 16) return value
  return value.slice(0, 8) + '…' + value.slice(-5)
}
export function age(seconds: number) {
  if (seconds < 5) return 'Just now'
  if (seconds < 60) return seconds + 's ago'
  if (seconds < 3600) return Math.floor(seconds / 60) + 'm ago'
  if (seconds < 86400) return Math.floor(seconds / 3600) + 'h ago'
  return Math.floor(seconds / 86400) + 'd ago'
}
export function stamp(timestamp: number) {
  return new Date(timestamp * 1000).toLocaleString('en-GB', { dateStyle: 'medium', timeStyle: 'medium' })
}
