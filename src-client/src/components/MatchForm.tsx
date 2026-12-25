import { useState, type FormEvent } from 'react'
import { toDateInput, toTimeInput } from '../lib/format'
import { createMatch, matchErrorMessage, updateMatch, type Match } from '../lib/matches'
import Field from './Field'

export default function MatchForm({
  match,
  onDone,
  onCancel,
}: {
  match?: Match
  onDone: () => void
  onCancel: () => void
}) {
  const [error, setError] = useState<string | null>(null)
  const [pending, setPending] = useState(false)
  const [today] = useState(() => toDateInput(new Date()))
  const start = match && new Date(match.starts_at)
  const end = match && new Date(match.ends_at)

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const form = new FormData(event.currentTarget)
    const value = (name: string) => String(form.get(name) ?? '')

    const startsAt = new Date(`${value('date')}T${value('start')}`)
    const endsAt = new Date(`${value('date')}T${value('end')}`)
    // An end time at or before the start means the match finishes after midnight.
    if (endsAt <= startsAt) endsAt.setDate(endsAt.getDate() + 1)

    const input = {
      venue: value('venue'),
      city: value('city'),
      starts_at: startsAt.toISOString(),
      ends_at: endsAt.toISOString(),
      total_price: Math.round(Number(value('price')) * 100),
    }

    setError(null)
    setPending(true)
    try {
      await (match ? updateMatch(match.id, input) : createMatch(input))
      onDone()
    } catch (err) {
      setError(matchErrorMessage(err))
      setPending(false)
    }
  }

  return (
    <section className="mx-auto max-w-lg rounded-2xl border border-slate-200 bg-white p-6 shadow-sm">
      <h2 className="text-lg font-semibold">{match ? 'Modifică meciul' : 'Meci nou'}</h2>
      <p className="mt-1 text-sm text-slate-500">
        5 contra 5: două locuri de portar și opt de jucător de câmp.
      </p>

      <form onSubmit={handleSubmit} className="mt-4 space-y-4">
        <Field label="Teren" name="venue" maxLength={150} defaultValue={match?.venue} />
        <Field label="Oraș" name="city" maxLength={100} defaultValue={match?.city} />
        <Field
          label="Data"
          name="date"
          type="date"
          min={today}
          defaultValue={start && toDateInput(start)}
        />
        <div className="grid grid-cols-2 gap-4">
          <Field label="Începe la" name="start" type="time" defaultValue={start ? toTimeInput(start) : '20:00'} />
          <Field label="Se termină la" name="end" type="time" defaultValue={end ? toTimeInput(end) : '21:00'} />
        </div>
        <Field
          label="Prețul total al terenului (lei)"
          name="price"
          type="number"
          min={1}
          max={10000}
          step={0.01}
          defaultValue={match && match.total_price / 100}
        />

        {error && (
          <p role="alert" className="text-sm text-red-700">
            {error}
          </p>
        )}

        <div className="flex gap-3">
          <button
            type="submit"
            disabled={pending}
            className="flex-1 rounded-lg bg-emerald-700 px-4 py-2 font-medium text-white hover:bg-emerald-800 disabled:opacity-60"
          >
            {match ? 'Salvează' : 'Publică meciul'}
          </button>
          <button
            type="button"
            onClick={onCancel}
            className="rounded-lg border border-slate-300 px-4 py-2 font-medium hover:bg-slate-50"
          >
            Renunță
          </button>
        </div>
      </form>
    </section>
  )
}
