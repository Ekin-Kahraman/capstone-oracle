import { ChevronRight, ArrowUpRight, Check, Clock3 } from 'lucide-react'
import { Identifier } from './Activity'
import { Coin } from './graphics'
import {
  dollars,
  processed,
  sepoliaExplorer,
  shortId,
  stamp,
  updateCount,
  type Job,
  type Price,
  type Progress,
  type Snapshot,
} from './oracle'

export function PriceRecord({
  data,
  price,
  contractUrl,
}: {
  data: Snapshot
  price: Price
  contractUrl?: string
}) {
  const events = data.events.filter((event) => event.pair === price.pair)
  return (
    <>
      <div className="record-summary">
        <Coin pair={price.pair} />
        <div>
          <h3>{price.pair}</h3>
          <small>{updateCount(price.count)}</small>
        </div>
        <strong>{price.count ? dollars(price.value) : '—'}</strong>
      </div>
      <dl>
        <div>
          <dt>Last recorded</dt>
          <dd>{price.count ? stamp(price.timestamp) : 'Awaiting first write'}</dd>
        </div>
        <div>
          <dt>Redis at last sync</dt>
          <dd>{price.cacheSeconds > 0 ? price.cacheSeconds + 's remaining' : 'Not cached'}</dd>
        </div>
        <div>
          <dt>Contract</dt>
          <dd>
            <Identifier value={data.contract} link={contractUrl} />
          </dd>
        </div>
      </dl>
      <p className="mt-5">
        The worker uses a fixed price for each pair. Each new write increases the update count, even when
        the price stays the same.
      </p>
      {events.length > 0 && (
        <section className="events">
          <h3>Recent transactions</h3>
          {events.map((event) => (
            <div key={event.tx}>
              <div>
                <b>{dollars(event.value)}</b>
                <Identifier value={event.tx} link={contractUrl && sepoliaExplorer + '/tx/' + event.tx} />
              </div>
              <div>
                <span>{stamp(event.timestamp)}</span>
                <span>Block #{event.block.toLocaleString('en-GB')}</span>
              </div>
              <div>
                Submitter
                <Identifier
                  value={event.submitter}
                  link={contractUrl && sepoliaExplorer + '/address/' + event.submitter}
                />
              </div>
            </div>
          ))}
        </section>
      )}
      {contractUrl && (
        <a className="primary mt-5" href={contractUrl} target="_blank" rel="noreferrer">
          View contract on Etherscan <ArrowUpRight size={16} />
        </a>
      )}
    </>
  )
}

export function RequestTracker({
  data,
  progress,
  onSelect,
  onRecord,
}: {
  data: Snapshot
  progress: Progress | null
  onSelect: (job: Job) => void
  onRecord: (pair: string) => void
}) {
  if (!progress) return <p className="empty">No requests yet. A new request will appear here.</p>
  const { request, job, done, price, newRecord } = progress
  return (
    <div className="tracker">
      <section className="job-list">
        <h3>Recent requests</h3>
        <div>
          {data.queue.jobs.map((item) => {
            const finished = processed(item, data.queue)
            return (
              <button
                key={item.id}
                aria-label={'View request ' + item.id}
                aria-pressed={request.id === item.id}
                onClick={() => onSelect(item)}
              >
                <Coin pair={item.pair} small />
                <span>
                  <b>{item.pair}</b>
                  <small>{shortId(item.id)}</small>
                </span>
                <span>
                  <span className={'badge ' + (finished ? 'ok' : 'waiting')}>
                    <i /> {finished ? 'Processed' : 'Queued'}
                  </span>
                  <small title={stamp(item.timestamp)}>
                    {new Date(item.timestamp * 1000).toLocaleTimeString('en-GB')}
                  </small>
                </span>
                <ChevronRight size={16} />
              </button>
            )
          })}
          {!data.queue.jobs.length && <p>Waiting for the first queue update.</p>}
        </div>
      </section>
      <section className="job-detail" aria-label="Request details">
        <div className="detail-title">
          <h3>{request.pair} request</h3>
          <Identifier value={request.id} full />
        </div>
        <ol className="progress" aria-live="polite">
          <li>
            <Check size={16} />
            <h4>Accepted by the Go API</h4>
            <p>The API validated {request.pair} and returned a request ID.</p>
          </li>
          <li>
            <Check size={16} />
            <h4>Queued in Kafka {job && <time>{stamp(job.timestamp)}</time>}</h4>
            <p>
              {job
                ? 'Recorded on ' + data.queue.topic + ' at offset #' + job.offset + '.'
                : 'The monitor has no offset for this ID in the latest 20 jobs.'}
            </p>
          </li>
          <li>
            {done ? <Check size={16} /> : <Clock3 size={16} className="waiting" />}
            <h4>
              {done
                ? 'Processed by the worker'
                : job
                  ? 'Waiting for the worker'
                  : 'Checking worker status'}
            </h4>
            <p>
              {done
                ? 'The worker committed the job. A cached price can skip a new transaction.'
                : 'The dashboard checks Kafka for the next update automatically.'}
            </p>
          </li>
        </ol>
        {price && (
          <button className="pair-state" onClick={() => onRecord(price.pair)}>
            <span>
              <b>
                {newRecord ? 'New ' : 'Latest '}
                {price.pair} record
              </b>
              <small>{price.count ? stamp(price.timestamp) : 'Awaiting the first write'}</small>
            </span>
            <span>
              <b>{price.count ? dollars(price.value) : '—'}</b>
              <small>
                {newRecord && request.beforeCount + ' → '}
                {updateCount(price.count)}
              </small>
            </span>
            <ChevronRight size={16} />
          </button>
        )}
        <p className="pair-note">
          Redis and contract data apply to the pair. Neither stores the request ID.
        </p>
      </section>
    </div>
  )
}
