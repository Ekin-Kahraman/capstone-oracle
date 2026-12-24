import { ArrowUpRight, ChevronRight, CircleHelp } from 'lucide-react'
import { Station } from './graphics'
import { type Snapshot } from './oracle'

export function stages(data: Snapshot) {
  const { queue, prices } = data
  const cached = prices.filter((p) => p.cacheSeconds > 0).length
  const lag = Math.max(0, queue.end - queue.committed)
  return [
    {
      name: 'Go API',
      metric: data.writable ? 'Accepting requests' : 'Read-only',
      text: 'The dashboard checks the demo password and rate limits each submission on the server. The Go API validates the pair and returns a job ID after publishing it to Kafka.',
      facts: [
        ['Endpoint', 'POST /oracle/request'],
        ['Supported pairs', prices.map((p) => p.pair).join(', ')],
      ],
    },
    {
      name: 'Kafka',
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
      metric: cached + ' of ' + prices.length + ' cached',
      text: 'A price stays in Redis for 60 seconds. Another request during this window can finish without paying for a second transaction. This view shows current expiry times, not past cache hits.',
      facts: prices.map((p) => [
        p.pair,
        p.cacheSeconds ? p.cacheSeconds + 's remaining at last sync' : 'Not cached',
      ]),
    },
    {
      name: 'Smart contract',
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

export function Pipeline({
  data,
  online,
  onOpen,
}: {
  data: Snapshot
  online: boolean
  onOpen: (index: number) => void
}) {
  return (
    <section className="pipeline" aria-label="Request pipeline">
      <div className="pipeline-header">
        <h2>Request pipeline</h2>
        <button onClick={() => onOpen(-1)}>
          <CircleHelp size={15} /> How it works
        </button>
      </div>
      <div className="stations">
        {stages(data).map((s, i) => (
          <button key={s.name} onClick={() => onOpen(i)} className="stage">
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
            <span className="metric">{!online && i === 0 ? 'Read-only' : s.metric}</span>
          </button>
        ))}
      </div>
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
              <h3>{s.name}</h3>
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
