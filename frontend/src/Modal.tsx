import { useEffect, useRef, useState, type FormEvent, type ReactNode } from 'react'
import { ArrowRight, CheckCircle2, Eye, EyeOff, LoaderCircle, LockKeyhole, X } from 'lucide-react'
import { Coin } from './graphics'
import { Identifier } from './Activity'
import { requestPrice, type Snapshot } from './oracle'

export function Modal({
  title,
  close,
  children,
}: {
  title: string
  close: () => void
  children: ReactNode
}) {
  const ref = useRef<HTMLDialogElement>(null)
  useEffect(() => {
    const element = ref.current!
    element.showModal()
    return () => element.close()
  }, [])
  return (
    <dialog
      ref={ref}
      aria-labelledby="modal-title"
      onCancel={close}
      onClick={(e) => {
        if (e.target === e.currentTarget) close()
      }}
    >
      <div className="modal-inner">
        <div className="flex items-center justify-between gap-4 mb-4">
          <h2 id="modal-title">{title}</h2>
          <button onClick={close} aria-label="Close" className="icon">
            <X size={20} />
          </button>
        </div>
        {children}
      </div>
    </dialog>
  )
}

export function RequestForm({
  data,
  selected,
  enabled,
  reload,
  close,
}: {
  data: Snapshot
  selected: string
  enabled: boolean
  reload: () => void
  close: () => void
}) {
  const [pair, setPair] = useState(selected)
  const [show, setShow] = useState(false)
  const [pending, setPending] = useState(false)
  const [error, setError] = useState('')
  const [id, setId] = useState('')
  const job = data.queue.jobs.find((j) => j.id === id)
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (!enabled || pending) return
    const form = event.currentTarget
    const password = String(new FormData(form).get('password'))
    setPending(true)
    setError('')
    try {
      const requestId = await requestPrice(pair, password)
      form.reset()
      setId(requestId)
      reload()
    } catch (err) {
      setError(
        err instanceof Error && err.name === 'Error'
          ? err.message
          : 'Connection interrupted. Check activity before retrying.',
      )
    } finally {
      setPending(false)
    }
  }
  if (id)
    return (
      <div className="receipt" aria-live="polite">
        <CheckCircle2 size={36} />
        <h3>
          {job && job.offset < data.queue.committed
            ? 'Worker processed ' + pair
            : 'Request accepted for ' + pair}
        </h3>
        <Identifier value={id} />
        <p>
          {job
            ? 'Kafka offset #' + job.offset + '. '
            : 'Waiting for Kafka to appear in the latest snapshot. '}
          If the price was cached, this request can finish without a new transaction.
        </p>
        <button className="primary w-full" onClick={close}>
          Done
        </button>
      </div>
    )
  return (
    <form onSubmit={submit}>
      <p>
        Request a simulated price through the live pipeline. The worker signs the transaction for you.
      </p>
      <fieldset className="mt-6">
        <legend>Asset pair</legend>
        <div className="choices">
          {data.prices.map((p) => (
            <button
              key={p.pair}
              type="button"
              aria-pressed={pair === p.pair}
              onClick={() => setPair(p.pair)}
            >
              <Coin pair={p.pair} small />
              {p.pair}
            </button>
          ))}
        </div>
      </fieldset>
      <label htmlFor="password" className="mt-5">
        Demo password
      </label>
      <div className="password">
        <LockKeyhole size={17} />
        <input
          type={show ? 'text' : 'password'}
          autoComplete="off"
          name="password"
          id="password"
          required
          maxLength={150}
          placeholder="Enter demo password"
        />
        <button
          type="button"
          className="icon"
          aria-label={show ? 'Hide password' : 'Show password'}
          onClick={() => setShow(!show)}
        >
          {show ? <EyeOff size={17} /> : <Eye size={17} />}
        </button>
      </div>
      {(!enabled || error) && (
        <p className="error" role="alert">
          {!enabled ? 'Read-only mode. Submissions are disabled.' : error}
        </p>
      )}
      <button type="submit" className="primary mt-6 w-full" disabled={!enabled || pending}>
        {pending ? (
          <>
            <LoaderCircle className="animate-spin" size={17} /> Submitting…
          </>
        ) : (
          <>
            Submit request <ArrowRight size={17} />
          </>
        )}
      </button>
    </form>
  )
}
