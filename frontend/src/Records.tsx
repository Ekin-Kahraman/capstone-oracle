import { ArrowRight, ArrowUpRight, Check, Clock3 } from 'lucide-react'
import { Identifier } from './Activity'
import { Coin } from './graphics'
import {
  dollars,
  processed,
  sepoliaExplorer,
  stamp,
  updateCount,
  type Job,
  type Price,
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

export function RequestDetails({
  data,
  request,
  onRecord,
}: {
  data: Snapshot
  request: Pick<Job, 'id' | 'pair'>
  onRecord: () => void
}) {
  const job = data.queue.jobs.find((item) => item.id === request.id)
  const done = job && processed(job, data.queue)
  return (
    <>
      <div className="record-summary">
        <Coin pair={request.pair} />
        <div>
          <h3>{request.pair}</h3>
          <Identifier value={request.id} full />
        </div>
      </div>
      <ol className="progress" aria-live="polite">
        <li>
          <Check size={16} />
          <h3>Accepted by Kafka</h3>
          <p>
            {job
              ? stamp(job.timestamp) + ' · Offset #' + job.offset
              : 'Request ID issued by the Go API.'}
          </p>
        </li>
        <li>
          {done ? <Check size={16} /> : <Clock3 size={16} className="waiting" />}
          <h3>
            {!job
              ? 'Checking worker status'
              : done
                ? 'Processed by the worker'
                : 'Waiting for the worker'}
          </h3>
          <p>
            {!job
              ? 'This ID is outside the latest 20 jobs. New requests can take a few seconds to appear.'
              : done
                ? 'Kafka shows the worker finished this job. A recent price in Redis can save a second write.'
                : 'The status updates when the worker commits this job in Kafka.'}
          </p>
        </li>
      </ol>
      <p>
        This ID tracks the request. The contract records prices without request IDs, so you can check the
        latest price separately.
      </p>
      <button className="primary w-full mt-5" onClick={onRecord}>
        View {request.pair} record <ArrowRight size={16} />
      </button>
    </>
  )
}
