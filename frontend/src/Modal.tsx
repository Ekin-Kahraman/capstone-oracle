import { useEffect, useRef, useState, type FormEvent, type ReactNode } from 'react'
import { ArrowRight, Eye, EyeOff, LoaderCircle, LockKeyhole, X } from 'lucide-react'
import { Coin } from './graphics'
import { requestPrice, type TrackedRequest, type Snapshot } from './oracle'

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
  onAccepted,
}: {
  data: Snapshot
  selected: string
  enabled: boolean
  reload: () => void
  onAccepted: (job: TrackedRequest) => void
}) {
  const [pair, setPair] = useState(selected)
  const [show, setShow] = useState(false)
  const [pending, setPending] = useState(false)
  const [error, setError] = useState('')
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
      const beforeCount = data.prices.find((price) => price.pair === pair)?.count
      if (form.isConnected) onAccepted({ id: requestId, pair, beforeCount })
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
  return (
    <form onSubmit={submit}>
      <p>
        The worker uses a fixed sample price. A new write changes the timestamp and update count. A
        cached price can skip the write for 60 seconds.
      </p>
      <fieldset className="mt-6" disabled={pending}>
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
            <LoaderCircle className="animate-spin" size={17} /> Sending to Go API…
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
