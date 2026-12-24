import { useState } from 'react'
import { ArrowRight, ArrowUpRight, Check, Copy, Search } from 'lucide-react'
import { Coin } from './graphics'
import { dollars, shortId, stamp, type Snapshot } from './oracle'

export function Identifier({ value, link }: { value: string; link?: string }) {
  const [copied, setCopied] = useState(false)
  async function copy() {
    try {
      await navigator.clipboard.writeText(value)
      setCopied(true)
      window.setTimeout(() => setCopied(false), 1600)
    } catch {
      window.prompt('Copy this identifier', value)
    }
  }
  return (
    <div className="identifier">
      {link ? (
        <a href={link} target="_blank" rel="noreferrer">
          {shortId(value)} <ArrowUpRight size={15} />
        </a>
      ) : (
        <span title={value}>{shortId(value)}</span>
      )}
      <button
        onClick={copy}
        title={copied ? 'Copied' : 'Copy identifier'}
        aria-label={copied ? 'Copied' : 'Copy ' + value}
      >
        {copied ? <Check size={14} /> : <Copy size={14} />}
      </button>
    </div>
  )
}

interface Props {
  data: Snapshot
  compact?: boolean
  transactions: boolean
  onChange?: (value: boolean) => void
  onAll?: () => void
}

export function Activity({ data, compact, transactions, onChange, onAll }: Props) {
  const [search, setSearch] = useState('')
  const list = transactions ? data.events : data.queue.jobs
  const filtered = list.filter((item) =>
    (item.pair + ' ' + ('tx' in item ? item.tx : item.id))
      .toLowerCase()
      .includes(search.trim().toLowerCase()),
  )
  const rows = compact ? filtered.slice(0, 5) : filtered
  return (
    <section className="panel activity">
      <div className="table-tools">
        <h2>{compact ? 'Recent activity' : onChange ? 'Activity log' : 'Price submissions'}</h2>
        {onChange && (
          <div className="tabs">
            <button aria-pressed={!transactions} onClick={() => onChange(false)}>
              Requests
            </button>
            <button aria-pressed={transactions} onClick={() => onChange(true)}>
              On-chain
            </button>
          </div>
        )}
        {compact ? (
          <button className="link" onClick={onAll}>
            View all <ArrowRight size={15} />
          </button>
        ) : (
          <label className="search">
            <Search size={16} />
            <input
              type="search"
              aria-label="Filter activity"
              placeholder="Search pair or ID"
              value={search}
              onChange={(e) => setSearch(e.target.value)}
            />
          </label>
        )}
      </div>
      <div className="overflow-x-auto">
        <table>
          <thead>
            <tr>
              <th>Asset pair</th>
              <th>{transactions ? 'Transaction' : 'Request ID'}</th>
              <th>{transactions ? 'Price' : 'Kafka offset'}</th>
              <th>Status</th>
              <th>Time</th>
            </tr>
          </thead>
          <tbody>
            {rows.map((item) => {
              const tx = 'tx' in item
              const done = tx || item.offset < data.queue.committed
              const id = tx ? item.tx : item.id
              const link =
                tx && data.chainId === 11155111
                  ? 'https://sepolia.etherscan.io/tx/' + item.tx
                  : undefined
              return (
                <tr key={tx ? item.tx : item.offset}>
                  <td>
                    <div className="flex items-center gap-2.5 font-semibold">
                      <Coin pair={item.pair} small />
                      {item.pair}
                    </div>
                  </td>
                  <td>
                    <Identifier value={id} link={link} />
                  </td>
                  <td>
                    {tx ? (
                      dollars(item.value)
                    ) : (
                      <>
                        <span className="offset-label">Offset </span>#{item.offset}
                      </>
                    )}
                  </td>
                  <td>
                    <span className={'badge ' + (done ? 'ok' : 'waiting')}>
                      <i />
                      {tx ? 'Mined' : done ? 'Processed' : 'Queued'}
                    </span>
                  </td>
                  <td>{stamp(item.timestamp)}</td>
                </tr>
              )
            })}
          </tbody>
        </table>
        {!rows.length && (
          <p className="empty">
            {search
              ? 'No matching activity.'
              : transactions
                ? 'No price submissions in the recent blocks.'
                : 'No requests on the topic yet.'}
          </p>
        )}
      </div>
      {!compact && (
        <p className="footnote">
          {transactions
            ? 'Up to 20 PriceSubmitted events from the latest ' +
              (data.chainId === 31337 ? '500' : '10') +
              ' blocks.'
            : 'Latest 20 jobs. Processed means the worker committed the Kafka offset. A cache hit can complete a job without a new transaction.'}
        </p>
      )}
    </section>
  )
}
