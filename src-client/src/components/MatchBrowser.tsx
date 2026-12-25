import { useCallback, useEffect, useState, type ChangeEvent, type FormEvent } from 'react'
import type { Account } from '../lib/auth'
import { listCities, listMatches, type Match, type MatchFilters } from '../lib/matches'
import Field, { inputClass } from './Field'
import MatchResults from './MatchResults'

const INITIAL: MatchFilters = {
  q: '',
  city: '',
  date: '',
  position: '',
  available: true,
  sort: 'starts_at',
  order: 'asc',
}

export default function MatchBrowser({
  account,
  onEdit,
  onLogin,
}: {
  account: Account | null
  onEdit: (match: Match) => void
  onLogin: () => void
}) {
  const [filters, setFilters] = useState(INITIAL)
  const [cities, setCities] = useState<string[]>([])
  const load = useCallback((page: number) => listMatches(filters, page), [filters])

  const loadCities = useCallback(() => {
    listCities()
      .then(setCities)
      .catch(() => undefined)
  }, [])
  useEffect(loadCities, [loadCities])

  function applyFilters(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const form = new FormData(event.currentTarget)
    const value = (name: string) => String(form.get(name) ?? '').trim()
    const [sort, order] = value('sort').split(':')
    setFilters({
      q: value('q'),
      city: value('city'),
      date: value('date'),
      position: value('position'),
      available: form.has('available'),
      sort,
      order,
    })
  }

  function submitOnChange(event: ChangeEvent<HTMLInputElement | HTMLSelectElement>) {
    event.currentTarget.form?.requestSubmit()
  }

  return (
    <>
      <h2 className="text-lg font-semibold">Următoarele meciuri</h2>
      <form
        onSubmit={applyFilters}
        className="mt-4 mb-6 grid gap-4 rounded-2xl border border-slate-200 bg-white p-5 shadow-sm sm:grid-cols-2"
      >
        <Field label="Caută după teren" name="q" type="search" required={false} maxLength={150} />
        <label className="block text-sm font-medium">
          Oraș
          <select name="city" className={inputClass} onChange={submitOnChange}>
            <option value="">Toate orașele</option>
            {cities.map((city) => (
              <option key={city}>{city}</option>
            ))}
          </select>
        </label>
        <Field label="Data" name="date" type="date" required={false} onChange={submitOnChange} />
        <label className="block text-sm font-medium">
          Loc liber pentru
          <select name="position" className={inputClass} onChange={submitOnChange}>
            <option value="">Orice post</option>
            <option value="goalkeeper">Portar</option>
            <option value="field">Jucător de câmp</option>
          </select>
        </label>
        <label className="block text-sm font-medium">
          Ordonează după
          <select name="sort" className={inputClass} onChange={submitOnChange}>
            <option value="starts_at:asc">Cele mai apropiate</option>
            <option value="starts_at:desc">Cele mai îndepărtate</option>
            <option value="cost:asc">Cost pe jucător, crescător</option>
            <option value="cost:desc">Cost pe jucător, descrescător</option>
          </select>
        </label>
        <div className="flex items-end justify-between gap-3">
          <label className="flex items-center gap-2 py-2 text-sm font-medium">
            <input
              type="checkbox"
              name="available"
              defaultChecked={INITIAL.available}
              onChange={submitOnChange}
              className="size-4 accent-emerald-700"
            />
            Doar cu locuri libere
          </label>
          <button
            type="submit"
            className="rounded-lg bg-emerald-700 px-4 py-2 font-medium text-white hover:bg-emerald-800"
          >
            Caută
          </button>
        </div>
      </form>

      <MatchResults
        key={JSON.stringify(filters)}
        load={load}
        emptyText="Niciun meci nu corespunde filtrelor."
        account={account}
        onEdit={onEdit}
        onChanged={loadCities}
        onLogin={onLogin}
      />
    </>
  )
}
