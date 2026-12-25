import { useEffect, useState } from 'react'
import { listParticipants, signUpErrorMessage, type Match, type Participant } from '../lib/matches'

const GROUPS = [
  { title: 'Portari', status: 'confirmed', position: 'goalkeeper' },
  { title: 'Jucători de câmp', status: 'confirmed', position: 'field' },
  { title: 'În așteptare, poartă', status: 'waitlisted', position: 'goalkeeper' },
  { title: 'În așteptare, câmp', status: 'waitlisted', position: 'field' },
] as const

export default function Participants({ match }: { match: Match }) {
  const [participants, setParticipants] = useState<Participant[] | null>(null)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    let ignore = false
    listParticipants(match.id)
      .then((list) => {
        if (ignore) return
        setParticipants(list)
        setError(null)
      })
      .catch((err: unknown) => {
        if (!ignore) setError(signUpErrorMessage(err))
      })
    return () => {
      ignore = true
    }
  }, [match])

  if (error) {
    return (
      <p role="alert" className="mt-3 text-sm text-red-700">
        {error}
      </p>
    )
  }
  if (!participants) return <p className="mt-3 text-sm text-slate-500">Se încarcă…</p>
  if (participants.length === 0) return <p className="mt-3 text-sm text-slate-500">Nu s-a înscris încă nimeni.</p>

  return (
    <div className="mt-3 grid gap-4 text-sm sm:grid-cols-2">
      {GROUPS.map((group) => {
        const members = participants.filter((p) => p.status === group.status && p.position === group.position)
        if (members.length === 0) return null
        return (
          <section key={group.title} className="min-w-0">
            <h4 className="text-slate-500">{group.title}</h4>
            <ol className="mt-1 list-inside list-decimal space-y-0.5">
              {members.map((p) => (
                <li key={p.id} className="break-words">
                  {p.user.name}
                </li>
              ))}
            </ol>
          </section>
        )
      })}
    </div>
  )
}
