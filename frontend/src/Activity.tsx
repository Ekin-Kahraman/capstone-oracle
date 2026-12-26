import { useState, type ReactNode } from 'react'
import { ArrowRight, ArrowUpRight, Check, Copy, Search } from 'lucide-react'
import { Coin } from './graphics'
import {
  dollars,
  latestRecords,
  processed,
  sepoliaExplorer,
  shortId,
  stamp,
  type Job,
  type Snapshot,
} from './oracle'

export function Identifier({
  value,
  link,
  full,
  onOpen,
}: {
  value: string
  link?: string
  full?: boolean
  onOpen?: () => void
}) {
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
      ) : onOpen ? (
        <button className="open-id" aria-label={'View request ' + value} onClick={onOpen}>
          {shortId(value)}
        </button>
      ) : (
        <span title={value}>{full ? value : shortId(value)}</span>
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
  onRequest?: (job: Job) => void
  onRecord: (pair: string) => void
  children?: ReactNode
}

export function Activity({
  data,
  compact,
  transactions,
  onChange,
  onAll,
  onRequest,
  onRecord,
  children,
}: Props) {
  const [search, setSearch] = useState('')
  const showRecords = transactions && !data.events.length
  const chainRows = showRecords ? latestRecords(data.prices) : data.events
  const list = transactions ? chainRows : data.queue.jobs
  const query = search.trim().toLowerCase()
  const filtered = list.filter((item) => {
    if (item.pair.toLowerCase().includes(query)) return true
    if ('id' in item) return item.id.toLowerCase().includes(query)
    if ('tx' in item) return item.tx.toLowerCase().includes(query)
    return false
  })
  const rows = compact ? filtered.slice(0, 5) : filtered
  const blocks = data.chainId === 31337 ? 500 : 10

  function changeTab(onChain: boolean) {
    if (onChain !== transactions) setSearch('')
    onChange?.(onChain)
  }

  function footnote() {
    if (showRecords && list.length > 0) {
      return `No new events in the last ${blocks} blocks. Showing the latest contract record for each pair.`
    }
    if (compact) return ''
    if (transactions) return `Up to 20 PriceSubmitted events from the latest ${blocks} blocks.`
    return 'Latest 20 jobs. Processed means the worker committed the Kafka offset. A cache hit can complete a job without a new transaction.'
  }

  const note = footnote()
  return (
    <section className="panel activity">
      <div className="table-tools">
        <h2>{compact ? 'Recent activity' : onChange ? 'Activity log' : 'Price submissions'}</h2>
        {onChange && (
          <div className="tabs">
            <button aria-pressed={!transactions} onClick={() => changeTab(false)}>
              Requests
            </button>
            <button aria-pressed={transactions} onClick={() => changeTab(true)}>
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
              placeholder={showRecords ? 'Search pair' : 'Search pair or ID'}
              value={search}
              onChange={(e) => setSearch(e.target.value)}
            />
          </label>
        )}
      </div>
      {compact && !transactions ? (
        children
      ) : (
        <div className="overflow-x-auto">
          <table>
            <thead>
              <tr>
                <th>Asset pair</th>
                <th>{showRecords ? 'Updates' : transactions ? 'Transaction' : 'Request ID'}</th>
                <th>{transactions ? 'Price' : 'Kafka offset'}</th>
                <th>Status</th>
                <th>Time</th>
              </tr>
            </thead>
            <tbody>
              {rows.map((item) => {
                const job = 'id' in item
                const done = !job || processed(item, data.queue)
                return (
                  <tr key={job ? item.id : 'tx' in item ? item.tx : item.pair}>
                    <td>
                      <button
                        className="pair-link flex items-center gap-2.5 font-semibold"
                        aria-label={'View ' + item.pair + ' price record'}
                        onClick={() => onRecord(item.pair)}
                      >
                        <Coin pair={item.pair} small />
                        {item.pair}
                      </button>
                    </td>
                    <td>
                      {job ? (
                        <Identifier value={item.id} onOpen={() => onRequest?.(item)} />
                      ) : 'tx' in item ? (
                        <Identifier
                          value={item.tx}
                          link={
                            data.chainId === 11155111 ? sepoliaExplorer + '/tx/' + item.tx : undefined
                          }
                        />
                      ) : (
                        <button className="link" onClick={() => onRecord(item.pair)}>
                          {item.count} {item.count === 1 ? 'update' : 'updates'} <ArrowRight size={14} />
                        </button>
                      )}
                    </td>
                    <td>
                      {!job ? (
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
                        {showRecords ? 'Recorded' : !job ? 'Mined' : done ? 'Processed' : 'Queued'}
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
                  ? 'No prices recorded on this contract yet.'
                  : 'No requests on the topic yet.'}
            </p>
          )}
        </div>
      )}
      {note && <p className="footnote">{note}</p>}
    </section>
  )
}
