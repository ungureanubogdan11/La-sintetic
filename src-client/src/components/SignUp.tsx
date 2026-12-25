import { useState } from 'react'
import type { Account } from '../lib/auth'
import {
  getMatch,
  joinMatch,
  signUpErrorMessage,
  withdrawFromMatch,
  type Match,
  type Position,
} from '../lib/matches'
import { actionClass, dangerClass } from './buttons'

const joinClass =
  'rounded-lg bg-emerald-700 px-3 py-1.5 text-sm font-medium text-white hover:bg-emerald-800 disabled:opacity-60'

const POSITIONS: { value: Position; join: string; wait: string; playing: string; waiting: string }[] = [
  {
    value: 'goalkeeper',
    join: 'Joc în poartă',
    wait: 'Aștept un loc în poartă',
    playing: 'Joci în poartă.',
    waiting: 'pentru poartă',
  },
  {
    value: 'field',
    join: 'Joc în câmp',
    wait: 'Aștept un loc în câmp',
    playing: 'Joci în câmp.',
    waiting: 'pentru câmp',
  },
]

export default function SignUp({
  match,
  account,
  onLogin,
  onUpdated,
}: {
  match: Match
  account: Account | null
  onLogin: () => void
  onUpdated: (match: Match) => void
}) {
  const [confirming, setConfirming] = useState(false)
  const [pending, setPending] = useState(false)
  const [error, setError] = useState<string | null>(null)

  async function run(action: () => Promise<unknown>) {
    setError(null)
    setPending(true)
    try {
      await action()
    } catch (err) {
      setError(signUpErrorMessage(err))
    }
    await getMatch(match.id)
      .then(onUpdated)
      .catch(() => undefined)
    setConfirming(false)
    setPending(false)
  }

  if (!account) {
    return (
      <button type="button" className={`mt-4 ${actionClass}`} onClick={onLogin}>
        Intră în cont ca să te înscrii
      </button>
    )
  }

  const mine = match.my_registration
  const position = POSITIONS.find((p) => p.value === mine?.position)

  return (
    <div className="mt-4">
      {mine && position ? (
        <div className="flex flex-wrap items-center gap-2 rounded-lg bg-emerald-50 p-3 text-sm">
          <p className="mr-auto font-medium text-emerald-900">
            {mine.status === 'confirmed'
              ? position.playing
              : `Ești pe lista de așteptare ${position.waiting}, locul ${mine.waitlist_place}.`}
          </p>
          {confirming ? (
            <>
              <button
                type="button"
                className={dangerClass}
                disabled={pending}
                onClick={() => run(() => withdrawFromMatch(match.id))}
              >
                Confirmă retragerea
              </button>
              <button type="button" className={actionClass} disabled={pending} onClick={() => setConfirming(false)}>
                Înapoi
              </button>
            </>
          ) : (
            <button type="button" className={actionClass} onClick={() => setConfirming(true)}>
              Mă retrag
            </button>
          )}
        </div>
      ) : (
        <div className="flex flex-wrap gap-2">
          {POSITIONS.map((p) => (
            <button
              key={p.value}
              type="button"
              className={match.slots[p.value].free > 0 ? joinClass : actionClass}
              disabled={pending}
              onClick={() => run(() => joinMatch(match.id, p.value))}
            >
              {match.slots[p.value].free > 0 ? p.join : p.wait}
            </button>
          ))}
        </div>
      )}
      {error && (
        <p role="alert" className="mt-2 text-sm text-red-700">
          {error}
        </p>
      )}
    </div>
  )
}
