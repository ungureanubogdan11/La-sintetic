import { useCallback, useState, type ChangeEvent, type FormEvent } from 'react'
import type { Account } from '../lib/auth'
import { listAllMatches, type Match } from '../lib/matches'
import type { UserFilters } from '../lib/users'
import { actionClass } from './buttons'
import Field, { inputClass } from './Field'
import MatchResults from './MatchResults'
import UserResults from './UserResults'

export type AdminTab = 'users' | 'matches'

const TABS: { value: AdminTab; label: string }[] = [
  { value: 'users', label: 'Utilizatori' },
  { value: 'matches', label: 'Toate meciurile' },
]

const formClass =
  'mt-4 mb-6 grid gap-4 rounded-2xl border border-slate-200 bg-white p-5 shadow-sm sm:grid-cols-2'

function submitOnChange(event: ChangeEvent<HTMLSelectElement>) {
  event.currentTarget.form?.requestSubmit()
}

function formValues(event: FormEvent<HTMLFormElement>) {
  event.preventDefault()
  const form = new FormData(event.currentTarget)
  return (name: string) => String(form.get(name) ?? '').trim()
}

function SearchButton() {
  return (
    <div className="flex items-end">
      <button
        type="submit"
        className="rounded-lg bg-emerald-700 px-4 py-2 font-medium text-white hover:bg-emerald-800"
      >
        Caută
      </button>
    </div>
  )
}

function UserAdmin({
  account,
  onAccountChanged,
}: {
  account: Account
  onAccountChanged: (account: Account) => void
}) {
  const [filters, setFilters] = useState<UserFilters>({ q: '', role: '', active: '', sort: 'name', order: 'asc' })

  function applyFilters(event: FormEvent<HTMLFormElement>) {
    const value = formValues(event)
    const [sort, order] = value('sort').split(':')
    setFilters({ q: value('q'), role: value('role'), active: value('active'), sort, order })
  }

  return (
    <>
      <form onSubmit={applyFilters} className={formClass}>
        <Field label="Caută după nume sau e-mail" name="q" type="search" required={false} maxLength={255} />
        <label className="block text-sm font-medium">
          Rol
          <select name="role" className={inputClass} onChange={submitOnChange}>
            <option value="">Toate rolurile</option>
            <option value="member">Membri</option>
            <option value="admin">Administratori</option>
          </select>
        </label>
        <label className="block text-sm font-medium">
          Stare
          <select name="active" className={inputClass} onChange={submitOnChange}>
            <option value="">Toate conturile</option>
            <option value="true">Active</option>
            <option value="false">Dezactivate</option>
          </select>
        </label>
        <label className="block text-sm font-medium">
          Ordonează după
          <select name="sort" className={inputClass} onChange={submitOnChange}>
            <option value="name:asc">Nume, A–Z</option>
            <option value="name:desc">Nume, Z–A</option>
            <option value="created_at:desc">Cele mai noi</option>
            <option value="created_at:asc">Cele mai vechi</option>
          </select>
        </label>
        <SearchButton />
      </form>
      <UserResults
        key={JSON.stringify(filters)}
        filters={filters}
        account={account}
        onAccountChanged={onAccountChanged}
      />
    </>
  )
}

function MatchAdmin({
  account,
  onEdit,
  onLogin,
}: {
  account: Account
  onEdit: (match: Match) => void
  onLogin: () => void
}) {
  const [filters, setFilters] = useState({ q: '', state: '' })
  const load = useCallback((page: number) => listAllMatches(filters, page), [filters])

  function applyFilters(event: FormEvent<HTMLFormElement>) {
    const value = formValues(event)
    setFilters({ q: value('q'), state: value('state') })
  }

  return (
    <>
      <form onSubmit={applyFilters} className={formClass}>
        <Field label="Caută după teren" name="q" type="search" required={false} maxLength={150} />
        <label className="block text-sm font-medium">
          Stare
          <select name="state" className={inputClass} onChange={submitOnChange}>
            <option value="">Toate meciurile</option>
            <option value="upcoming">Urmează</option>
            <option value="in_progress">În desfășurare</option>
            <option value="completed">Încheiate</option>
            <option value="cancelled">Anulate</option>
          </select>
        </label>
        <SearchButton />
      </form>
      <MatchResults
        key={JSON.stringify(filters)}
        load={load}
        emptyText="Niciun meci nu corespunde filtrelor."
        account={account}
        onEdit={onEdit}
        onLogin={onLogin}
      />
    </>
  )
}

export default function AdminPanel({
  tab,
  onTab,
  account,
  onAccountChanged,
  onEdit,
  onLogin,
}: {
  tab: AdminTab
  onTab: (tab: AdminTab) => void
  account: Account
  onAccountChanged: (account: Account) => void
  onEdit: (match: Match) => void
  onLogin: () => void
}) {
  return (
    <>
      <h2 className="text-lg font-semibold">Administrare</h2>
      <div className="mt-3 flex flex-wrap gap-2">
        {TABS.map((t) => (
          <button
            key={t.value}
            type="button"
            aria-pressed={tab === t.value}
            className={
              tab === t.value
                ? 'rounded-lg border border-emerald-700 bg-emerald-100 px-3 py-1.5 text-sm font-medium text-emerald-900'
                : actionClass
            }
            onClick={() => onTab(t.value)}
          >
            {t.label}
          </button>
        ))}
      </div>
      {tab === 'users' ? (
        <UserAdmin account={account} onAccountChanged={onAccountChanged} />
      ) : (
        <MatchAdmin account={account} onEdit={onEdit} onLogin={onLogin} />
      )}
    </>
  )
}
