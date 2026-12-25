import { useState } from 'react'
import { formatDay, formatLei, formatTime } from '../lib/format'
import { cancelMatch, deleteMatch, matchErrorMessage, PRIVATE_NAME, type Match, type Slots } from '../lib/matches'
import type { Account } from '../lib/auth'
import { actionClass, dangerClass, nameClass } from './buttons'
import { inputClass } from './Field'
import Participants from './Participants'
import ProfileDialog from './ProfileDialog'
import SignUp from './SignUp'

const STATES: Record<Match['state'], { label: string; className: string }> = {
  upcoming: { label: 'Urmează', className: 'bg-emerald-100 text-emerald-800' },
  in_progress: { label: 'În desfășurare', className: 'bg-amber-100 text-amber-800' },
  completed: { label: 'Încheiat', className: 'bg-slate-200 text-slate-700' },
  cancelled: { label: 'Anulat', className: 'bg-red-100 text-red-800' },
}

function SlotCount({ label, slots }: { label: string; slots: Slots }) {
  return (
    <div>
      <dt className="text-slate-500">{label}</dt>
      <dd className="font-medium">
        {slots.free === 0 ? 'Ocupat' : `${slots.free} din ${slots.total} libere`}
      </dd>
    </div>
  )
}

export default function MatchCard({
  match,
  account,
  onEdit,
  onChanged,
  onUpdated,
  onLogin,
}: {
  match: Match
  account: Account | null
  onEdit: (match: Match) => void
  onChanged: () => void
  onUpdated: (match: Match) => void
  onLogin: () => void
}) {
  const [confirming, setConfirming] = useState<'cancel' | 'delete' | null>(null)
  const [showParticipants, setShowParticipants] = useState(false)
  const [profileId, setProfileId] = useState<number | null>(null)
  const [reason, setReason] = useState('')
  const [pending, setPending] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const isAdmin = account?.role === 'admin'
  const organizer = match.organizer
  const canManage = isAdmin || (account !== null && account.id === organizer?.id)
  const isUpcoming = match.state === 'upcoming'
  const canDelete = canManage && (isAdmin || match.confirmed + match.waitlisted === 0)
  const state = STATES[match.state]

  async function confirm() {
    setError(null)
    setPending(true)
    try {
      await (confirming === 'cancel' ? cancelMatch(match.id, reason) : deleteMatch(match.id))
      setConfirming(null)
      onChanged()
    } catch (err) {
      setError(matchErrorMessage(err))
    } finally {
      setPending(false)
    }
  }

  function ask(action: 'cancel' | 'delete') {
    setError(null)
    setConfirming(action)
  }

  return (
    <article className="rounded-2xl border border-slate-200 bg-white p-5 shadow-sm">
      <div className="flex items-start justify-between gap-3">
        <div className="min-w-0">
          <h3 className="font-semibold break-words">{match.venue}</h3>
          <p className="text-sm break-words text-slate-500">
            {match.city} · organizat de{' '}
            {organizer ? (
              <button type="button" className={nameClass} onClick={() => setProfileId(organizer.id)}>
                {organizer.name}
              </button>
            ) : (
              PRIVATE_NAME
            )}
          </p>
        </div>
        <span className={`shrink-0 rounded-full px-2.5 py-0.5 text-xs font-medium ${state.className}`}>
          {state.label}
        </span>
      </div>

      <p className="mt-3 text-sm">
        {formatDay(match.starts_at)}, {formatTime(match.starts_at)}–{formatTime(match.ends_at)}
      </p>
      {match.cancel_reason && (
        <p className="mt-1 text-sm break-words text-red-700">Motiv: {match.cancel_reason}</p>
      )}

      <dl className="mt-4 grid grid-cols-2 gap-3 text-sm sm:grid-cols-4">
        <SlotCount label="Portari" slots={match.slots.goalkeeper} />
        <SlotCount label="Jucători de câmp" slots={match.slots.field} />
        <div>
          <dt className="text-slate-500">Preț teren</dt>
          <dd className="font-medium">{formatLei(match.total_price)}</dd>
        </div>
        {match.cost_per_player !== null && (
          <div>
            <dt className="text-slate-500">De persoană</dt>
            <dd className="font-medium">{formatLei(match.cost_per_player)}</dd>
          </div>
        )}
      </dl>
      {match.waitlisted > 0 && (
        <p className="mt-2 text-sm text-slate-500">În așteptare: {match.waitlisted}</p>
      )}

      {isUpcoming && <SignUp match={match} account={account} onLogin={onLogin} onUpdated={onUpdated} />}

      <div className="mt-3">
        <button
          type="button"
          aria-expanded={showParticipants}
          className="text-sm font-medium text-emerald-700 hover:underline"
          onClick={() => setShowParticipants(!showParticipants)}
        >
          {showParticipants ? 'Ascunde participanții' : 'Vezi participanții'}
        </button>
        {showParticipants && (
          <Participants
            match={match}
            canRemove={isAdmin && isUpcoming}
            onProfile={setProfileId}
            onUpdated={onUpdated}
          />
        )}
      </div>

      {confirming === null && ((canManage && isUpcoming) || canDelete) && (
        <div className="mt-4 flex flex-wrap gap-2">
          {canManage && isUpcoming && (
            <>
              <button type="button" className={actionClass} onClick={() => onEdit(match)}>
                Modifică
              </button>
              <button type="button" className={actionClass} onClick={() => ask('cancel')}>
                Anulează meciul
              </button>
            </>
          )}
          {canDelete && (
            <button type="button" className={actionClass} onClick={() => ask('delete')}>
              Șterge
            </button>
          )}
        </div>
      )}

      {confirming && (
        <div className="mt-4 rounded-lg bg-slate-50 p-3 text-sm">
          {confirming === 'cancel' ? (
            <label className="block font-medium">
              Motivul anulării (opțional)
              <input
                className={inputClass}
                maxLength={500}
                value={reason}
                onChange={(e) => setReason(e.target.value)}
              />
            </label>
          ) : (
            <p>Meciul va fi șters definitiv.</p>
          )}
          <div className="mt-3 flex flex-wrap gap-2">
            <button type="button" className={dangerClass} disabled={pending} onClick={confirm}>
              {confirming === 'cancel' ? 'Confirmă anularea' : 'Șterge definitiv'}
            </button>
            <button type="button" className={actionClass} disabled={pending} onClick={() => setConfirming(null)}>
              Înapoi
            </button>
          </div>
        </div>
      )}
      {error && (
        <p role="alert" className="mt-3 text-sm text-red-700">
          {error}
        </p>
      )}
      {profileId !== null && (
        <ProfileDialog userId={profileId} onClose={() => setProfileId(null)} onLogin={onLogin} />
      )}
    </article>
  )
}
