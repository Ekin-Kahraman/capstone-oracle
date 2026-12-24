import { useEffect, useState } from 'react'
import { ArrowUpRight, Check, ChevronRight, CircleHelp, Clock3, Play, X } from 'lucide-react'
import { Station } from './graphics'
import { dollars, shortId, type Progress, type Snapshot } from './oracle'

export function stages(data: Snapshot) {
  const { queue, prices } = data
  const cached = prices.filter((p) => p.cacheSeconds > 0).length
  const lag = Math.max(0, queue.end - queue.committed)
  return [
    {
      name: 'Go API',
      guide: 'The API validates the pair and returns a request ID once Kafka accepts the job.',
      metric: data.writable ? 'Accepting requests' : 'Read-only',
      text: 'The dashboard checks the demo password and rate limits each submission on the server. The Go API validates the pair and returns a job ID after publishing it to Kafka.',
      facts: [
        ['Endpoint', 'POST /oracle/request'],
        ['Supported pairs', prices.map((p) => p.pair).join(', ')],
      ],
    },
    {
      name: 'Kafka',
      guide: 'Kafka queues the request. Its offset tells the worker where to find it.',
      metric: lag + ' pending',
      text: 'Kafka holds requests until the worker can process them. The monitor reads the queue without taking jobs from the worker.',
      facts: [
        ['Topic', queue.topic],
        ['Partition', '0'],
        ['Next offset', queue.end],
        ['Pending jobs', lag],
      ],
    },
    {
      name: 'Go worker',
      guide: 'The worker reads the pair and checks Redis before sending a transaction.',
      metric: queue.workers + ' active',
      text: 'The worker reads the requested pair, checks Redis and submits a simulated price if it needs to. A successful job advances the consumer group offset.',
      facts: [
        ['Consumer group', queue.group],
        ['Active consumers', queue.workers],
        ['Committed offset', queue.committed],
      ],
    },
    {
      name: 'Redis',
      guide: 'A price cached less than 60 seconds ago lets the worker skip a new write.',
      metric: cached + ' of ' + prices.length + ' cached',
      text: 'A price stays in Redis for 60 seconds. Another request during this window can finish without paying for a second transaction. This view shows current expiry times, not past cache hits.',
      facts: prices.map((p) => [
        p.pair,
        p.cacheSeconds ? p.cacheSeconds + 's remaining at last sync' : 'Not cached',
      ]),
    },
    {
      name: 'Smart contract',
      guide:
        'On a cache miss, the worker sends a price. Once mined, the contract records it and emits an event.',
      metric: 'Block #' + data.block.toLocaleString(),
      text: 'OracleConsumer checks the sender and price, records each update and emits a PriceSubmitted event. A transaction listed here has been included in a block.',
      facts: [
        ['Network', data.chainId === 31337 ? 'Anvil' : 'Ethereum Sepolia'],
        ['Contract', 'OracleConsumer'],
        ['Total updates', prices.reduce((sum, p) => sum + p.count, 0)],
      ],
    },
  ]
}

function requestReadings(progress: Progress, online: boolean) {
  const { job, done, price, newRecord } = progress
  const worker = job ? 'Waiting' : 'Checking'
  return [
    { state: 'done', label: 'Accepted' },
    { state: 'done', label: job ? 'Offset #' + job.offset : 'Queued' },
    {
      state: done ? 'done' : online ? 'pending' : 'paused',
      label: done ? 'Processed' : online ? worker : 'Paused',
    },
    {
      state: price?.cacheSeconds ? 'updated' : 'info',
      label: price?.cacheSeconds ? 'Cached · ' + price.cacheSeconds + 's' : 'No cached price',
    },
    {
      state: newRecord ? 'updated' : 'info',
      label: price?.count ? (newRecord ? 'New ' : 'Latest ') + dollars(price.value) : 'Awaiting data',
    },
  ]
}

export function Pipeline({
  data,
  online,
  progress,
  onOpen,
}: {
  data: Snapshot
  online: boolean
  progress: Progress | null
  onOpen: (index: number) => void
}) {
  const entries = stages(data)
  // The walkthrough highlights the architecture. Only the snapshot sets the status labels.
  const [step, setStep] = useState<number | null>(null)
  useEffect(() => {
    if (step === null) return
    const timer = window.setTimeout(() => setStep(step === 4 ? null : step + 1), 4200)
    return () => window.clearTimeout(timer)
  }, [step])

  const readings = progress ? requestReadings(progress, online) : null

  return (
    <section className="pipeline" id="pipeline" aria-label="Request pipeline" tabIndex={-1}>
      <div className="pipeline-header">
        <div className="pipeline-title">
          <h2>Request pipeline</h2>
          {progress && (
            <span>
              {progress.request.pair} · {shortId(progress.request.id)}
            </span>
          )}
        </div>
        <div className="flex gap-2">
          <button onClick={() => setStep(step === null ? 0 : null)}>
            {step === null ? (
              <>
                <Play size={14} /> Play walkthrough
              </>
            ) : (
              <>
                <X size={15} /> End walkthrough
              </>
            )}
          </button>
          <button aria-label="How it works" onClick={() => onOpen(-1)}>
            <CircleHelp size={15} /> <span>How it works</span>
          </button>
        </div>
      </div>
      <div className="stations">
        {entries.map((s, i) => {
          const reading = readings?.[i]
          const metric = !online && i === 0 ? 'Read-only' : s.metric
          return (
            <button
              key={s.name}
              onClick={() => onOpen(i)}
              className="stage"
              data-current={step === i}
              data-state={reading?.state}
              title={s.name + ' · ' + metric}
            >
              {i !== 4 && (
                <span className="wire" aria-hidden="true">
                  <ChevronRight size={16} />
                </span>
              )}
              <Station index={i} />
              <span className="name">
                {s.name}
                <ArrowUpRight size={13} />
              </span>
              <span className="metric">
                {reading?.state === 'done' && <Check size={14} />}
                {reading?.state === 'pending' && <Clock3 size={13} />}
                {reading?.label ?? metric}
              </span>
            </button>
          )
        })}
      </div>
      {step !== null && (
        <div className="walkthrough" role="status">
          <b>
            {step + 1} / 5 · {entries[step].name}
          </b>
          <span>{entries[step].guide}</span>
          <button className="flex items-center" onClick={() => setStep(step === 4 ? null : step + 1)}>
            {step === 4 ? 'Done' : 'Next'} <ChevronRight size={15} />
          </button>
        </div>
      )}
    </section>
  )
}

export function StageInfo({ data, index }: { data: Snapshot; index: number }) {
  const entries = stages(data)
  if (index < 0)
    return (
      <div className="guide">
        <p>
          Try requesting ETH/USD twice within a minute. Two requests can produce just one on-chain
          update.
        </p>
        {entries.map((s, i) => (
          <div key={s.name}>
            <b>{i + 1}</b>
            <div>
              <h3>
                {s.name} <span className="text-xs font-medium text-slate-500">· {s.metric}</span>
              </h3>
              <p>{s.text}</p>
            </div>
          </div>
        ))}
      </div>
    )
  const stage = entries[index]
  return (
    <>
      <p>{stage.text}</p>
      <dl>
        {stage.facts.map(([key, value]) => (
          <div key={key}>
            <dt>{key}</dt>
            <dd>{value}</dd>
          </div>
        ))}
      </dl>
    </>
  )
}
