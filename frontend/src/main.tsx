import { useEffect, useState } from 'react'
import { createRoot } from 'react-dom/client'
import {
  ArrowUpRight,
  ChevronRight,
  Clock3,
  Database,
  Info,
  Network,
  Plus,
  RefreshCw,
  WifiOff,
} from 'lucide-react'
import '@fontsource-variable/inter'
import './style.css'
import { Activity, Identifier } from './Activity'
import { Pipeline, StageInfo, stages } from './Pipeline'
import { Coin } from './graphics'
import { Modal, RequestForm } from './Modal'
import { PriceRecord, RequestTracker } from './Records'
import {
  age,
  dollars,
  requestProgress,
  sepoliaExplorer,
  stamp,
  updateCount,
  useOracle,
  type TrackedRequest,
  type Snapshot,
} from './oracle'

const pages = ['Overview', 'Activity', 'Contract']
const pageFromHash = () =>
  pages.find((name) => name.toLowerCase() === location.hash.slice(1)) ?? pages[0]

function App() {
  const [page, setPage] = useState(pageFromHash)
  const [transactions, setTransactions] = useState(false)
  const [stage, setStage] = useState<number | null>(null)
  const [selected, setSelected] = useState('')
  const [recordPair, setRecordPair] = useState('')
  const [request, setRequest] = useState<TrackedRequest | null>(null)
  const [info, setInfo] = useState(false)
  const { data, status, loading, reload } = useOracle()
  const online = status === 'live'
  const enabled = online && !!data?.writable
  const record = data?.prices.find((price) => price.pair === recordPair)
  const current = request ?? data?.queue.jobs[0]
  const progress = data && current ? requestProgress(data, current) : null
  const contractUrl =
    data?.chainId === 11155111 ? sepoliaExplorer + '/address/' + data.contract : undefined

  useEffect(() => {
    function navigate() {
      setPage(pageFromHash())
      window.scrollTo(0, 0)
    }
    window.addEventListener('hashchange', navigate)
    return () => window.removeEventListener('hashchange', navigate)
  }, [])

  function follow(job: TrackedRequest) {
    setSelected('')
    setTransactions(false)
    setRequest(job)
    if (page !== 'Overview') location.hash = 'overview'
  }

  useEffect(() => {
    if (page !== 'Overview' || !request) return
    const pipeline = document.getElementById('pipeline')
    if (!pipeline) return
    pipeline.focus({ preventScroll: true })
    if (pipeline.getBoundingClientRect().top < 0 || request.beforeCount !== undefined) {
      pipeline.scrollIntoView({ block: 'start' })
    }
  }, [page, request])

  return (
    <>
      <header>
        <div className="wrap toolbar">
          <a className="brand" href="#overview">
            <img src="/mark.svg" width="33" height="33" alt="" />
            Ethereum Price Oracle
          </a>
          <nav>
            {pages.map((name) => {
              if (name === 'Contract') {
                return (
                  <a
                    key={name}
                    href={contractUrl ?? sepoliaExplorer}
                    target="_blank"
                    rel="noreferrer"
                    title={contractUrl ? 'View contract on Sepolia Etherscan' : 'Open Sepolia Etherscan'}
                  >
                    <span className="flex items-center gap-1">
                      Contract <ArrowUpRight size={14} />
                    </span>
                  </a>
                )
              }
              return (
                <a
                  key={name}
                  href={'#' + name.toLowerCase()}
                  aria-current={page === name ? 'page' : undefined}
                >
                  {name}
                </a>
              )
            })}
          </nav>
          <div className="system">
            <span className="network">
              <Network size={15} />
              {!data ? 'Network' : data.chainId === 31337 ? 'Local Anvil' : 'Sepolia'}
            </span>
            <span className={'connection ' + status}>
              <i />
              {online ? 'Live' : status === 'offline' ? 'Offline' : 'Connecting'}
            </span>
          </div>
        </div>
      </header>
      <main className="wrap">
        {!online && status !== 'connecting' && (
          <div className="notice" role="status">
            <WifiOff size={18} />
            <div>
              <strong>Read-only mode.</strong>{' '}
              {data ? 'Showing cached data from ' + stamp(data.updated) + '. ' : ''}Reconnecting
              automatically.
            </div>
            <button onClick={reload}>Retry</button>
          </div>
        )}
        {online && !enabled && (
          <div className="notice">
            <Info size={18} />
            Read-only mode. Price submissions are unavailable.
          </div>
        )}
        <div className="titlebar">
          <div className="flex items-center gap-3">
            <h1>
              {page === 'Overview' ? 'Price feeds' : page === 'Contract' ? 'Smart contract' : 'Activity'}
            </h1>
            {page === 'Overview' && (
              <button className="simulated" onClick={() => setInfo(true)}>
                Simulated <Info size={13} />
              </button>
            )}
          </div>
          <div className="actions">
            {data && (
              <span className="sync">
                Last sync {new Date(data.updated * 1000).toLocaleTimeString('en-GB')}
              </span>
            )}
            <button
              className="refresh"
              title="Refresh"
              aria-label="Refresh"
              onClick={reload}
              disabled={loading}
            >
              <RefreshCw className={loading ? 'animate-spin' : ''} size={16} />
            </button>
            <button className="primary" disabled={!enabled} onClick={() => setSelected('ETH/USD')}>
              <Plus size={18} />
              Request price
            </button>
          </div>
        </div>
        {!data ? (
          <section className="panel placeholder">
            {status === 'connecting' ? (
              <>
                <RefreshCw className="animate-spin" size={24} />
                Connecting to the oracle…
              </>
            ) : (
              <>
                <WifiOff size={25} />
                No saved readings on this browser yet. Waiting for the monitor.
              </>
            )}
          </section>
        ) : (
          <>
            {page === 'Overview' && (
              <>
                <section className="prices" aria-label="Price feeds">
                  {data.prices.map((p) => (
                    <article key={p.pair} className="panel price">
                      <div className="flex items-center justify-between">
                        <div className="flex items-center gap-2.5">
                          <Coin pair={p.pair} />
                          <h2>
                            {p.pair.slice(0, 3)}
                            <span> / USD</span>
                          </h2>
                        </div>
                        <span className="age" title={p.timestamp ? stamp(p.timestamp) : 'No submission'}>
                          <Clock3 size={14} />
                          {p.timestamp ? age(data.updated - p.timestamp) : 'Awaiting data'}
                        </span>
                      </div>
                      <div className="value-row">
                        <strong>{p.count ? dollars(p.value) : '—'}</strong>
                        <button
                          disabled={!enabled}
                          aria-label={'Request ' + p.pair}
                          title={'Request ' + p.pair}
                          onClick={() => setSelected(p.pair)}
                        >
                          <Plus size={18} />
                        </button>
                      </div>
                      <button
                        className="record-link"
                        aria-label={'View ' + p.pair + ' record, ' + updateCount(p.count)}
                        onClick={() => setRecordPair(p.pair)}
                      >
                        <span>{updateCount(p.count)}</span>
                        <span className="flex items-center gap-1">
                          View record <ChevronRight size={14} />
                        </span>
                      </button>
                      {p.cacheSeconds > 0 && (
                        <div
                          className="cache-meter"
                          title={p.cacheSeconds + 's left at last sync'}
                          style={{ width: (p.cacheSeconds / 60) * 100 + '%' }}
                        />
                      )}
                    </article>
                  ))}
                </section>
                <Pipeline
                  key={current?.id}
                  data={data}
                  progress={progress}
                  online={online}
                  onOpen={setStage}
                />
              </>
            )}
            {page === 'Contract' ? (
              <Contract data={data} contractUrl={contractUrl} onRecord={setRecordPair} />
            ) : (
              <Activity
                key={page}
                data={data}
                compact={page === 'Overview'}
                transactions={transactions}
                onRequest={follow}
                onRecord={setRecordPair}
                onChange={setTransactions}
                onAll={() => {
                  location.hash = 'activity'
                }}
              >
                <RequestTracker
                  data={data}
                  progress={progress}
                  onSelect={follow}
                  onRecord={setRecordPair}
                />
              </Activity>
            )}
            {record && (
              <Modal title="Price record" close={() => setRecordPair('')}>
                <PriceRecord data={data} price={record} contractUrl={contractUrl} />
              </Modal>
            )}
            {selected && (
              <Modal title="Request price" close={() => setSelected('')}>
                <RequestForm
                  data={data}
                  selected={selected}
                  enabled={enabled}
                  reload={reload}
                  onAccepted={follow}
                />
              </Modal>
            )}
            {stage !== null && (
              <Modal
                title={stage < 0 ? 'How it works' : stages(data)[stage].name}
                close={() => setStage(null)}
              >
                <StageInfo data={data} index={stage} />
                {stage === 4 && (
                  <a className="link mt-5" href="#contract" onClick={() => setStage(null)}>
                    View contract details and history
                  </a>
                )}
              </Modal>
            )}
          </>
        )}
        {info && (
          <Modal title="Simulated prices" close={() => setInfo(false)}>
            <p>
              The worker uses fixed sample prices for ETH, BTC and SOL. Each price shown here comes from
              the deployed contract. The Kafka jobs, Redis entries and transactions are real.
            </p>
          </Modal>
        )}
      </main>
      <footer className="wrap">
        <span>Ethereum Price Oracle</span>
        <span>Local time · {Intl.DateTimeFormat().resolvedOptions().timeZone}</span>
      </footer>
    </>
  )
}

function Contract({
  data,
  contractUrl,
  onRecord,
}: {
  data: Snapshot
  contractUrl?: string
  onRecord: (pair: string) => void
}) {
  return (
    <>
      <section className="panel contract">
        <div className="flex items-center gap-3">
          <Database size={21} />
          <h2>OracleConsumer</h2>
        </div>
        <dl>
          <div>
            <dt>Address</dt>
            <dd>
              <Identifier value={data.contract} link={contractUrl} />
            </dd>
          </div>
          <div>
            <dt>Chain ID</dt>
            <dd>{data.chainId}</dd>
          </div>
          <div>
            <dt>Latest block</dt>
            <dd>#{data.block.toLocaleString()}</dd>
          </div>
          <div>
            <dt>Total price updates</dt>
            <dd>{data.prices.reduce((total, p) => total + p.count, 0)}</dd>
          </div>
        </dl>
        {data.chainId === 31337 && (
          <div className="mt-4 flex flex-wrap items-center gap-2 text-sm text-slate-600">
            This contract runs locally on Anvil. Etherscan only shows public networks.
            <a className="link" href={sepoliaExplorer} target="_blank" rel="noreferrer">
              Explore Sepolia on Etherscan <ArrowUpRight size={15} />
            </a>
          </div>
        )}
      </section>
      <Activity data={data} transactions onRecord={onRecord} />
    </>
  )
}

createRoot(document.getElementById('root')!).render(<App />)
