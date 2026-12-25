import { useState, type FormEvent } from 'react'
import type { Account } from '../lib/auth'
import { setUserActive, updateUser, userErrorMessage, type User } from '../lib/users'
import { actionClass, dangerClass } from './buttons'
import Field, { inputClass } from './Field'

export default function UserCard({
  user,
  isSelf,
  onUpdated,
}: {
  user: User
  isSelf: boolean
  onUpdated: (user: User) => void
}) {
  const [mode, setMode] = useState<'view' | 'edit' | 'deactivate'>('view')
  const [pending, setPending] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const isActive = user.deactivated_at === null

  function open(next: typeof mode) {
    setError(null)
    setMode(next)
  }

  async function run(action: () => Promise<User>) {
    setError(null)
    setPending(true)
    try {
      onUpdated(await action())
      setMode('view')
    } catch (err) {
      setError(userErrorMessage(err))
    } finally {
      setPending(false)
    }
  }

  function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const form = new FormData(event.currentTarget)
    const role = form.get('role') as Account['role'] | null
    void run(() =>
      updateUser(user.id, {
        name: String(form.get('name')),
        email: String(form.get('email')),
        ...(role && { role }),
      }),
    )
  }

  return (
    <article className="rounded-2xl border border-slate-200 bg-white p-5 shadow-sm">
      <div className="flex items-start justify-between gap-3">
        <div className="min-w-0">
          <h3 className="font-semibold break-words">
            {user.name}
            {isSelf && <span className="font-normal text-slate-500"> (tu)</span>}
          </h3>
          <p className="text-sm break-words text-slate-500">{user.email}</p>
          <p className="text-sm text-slate-500">
            Cont creat la {new Date(user.created_at).toLocaleDateString('ro-RO')}
          </p>
        </div>
        <div className="flex shrink-0 flex-col items-end gap-1 text-xs font-medium">
          {user.role === 'admin' && (
            <span className="rounded-full bg-amber-100 px-2.5 py-0.5 text-amber-800">Administrator</span>
          )}
          {!isActive && <span className="rounded-full bg-red-100 px-2.5 py-0.5 text-red-800">Dezactivat</span>}
        </div>
      </div>

      {mode === 'view' && (
        <div className="mt-4 flex flex-wrap gap-2">
          <button type="button" className={actionClass} onClick={() => open('edit')}>
            Modifică
          </button>
          {isActive && !isSelf && (
            <button type="button" className={actionClass} onClick={() => open('deactivate')}>
              Dezactivează
            </button>
          )}
          {!isActive && (
            <button
              type="button"
              className={actionClass}
              disabled={pending}
              onClick={() => run(() => setUserActive(user.id, true))}
            >
              Reactivează
            </button>
          )}
        </div>
      )}

      {mode === 'edit' && (
        <form onSubmit={save} className="mt-4 grid gap-4 sm:grid-cols-2">
          <Field label="Nume" name="name" defaultValue={user.name} maxLength={100} />
          <Field label="E-mail" name="email" type="email" defaultValue={user.email} maxLength={255} />
          {!isSelf && (
            <label className="block text-sm font-medium">
              Rol
              <select name="role" defaultValue={user.role} className={inputClass}>
                <option value="member">Membru</option>
                <option value="admin">Administrator</option>
              </select>
            </label>
          )}
          <div className="flex flex-wrap items-end gap-2 sm:col-span-2">
            <button type="submit" className={actionClass} disabled={pending}>
              Salvează
            </button>
            <button type="button" className={actionClass} disabled={pending} onClick={() => open('view')}>
              Înapoi
            </button>
          </div>
        </form>
      )}

      {mode === 'deactivate' && (
        <div className="mt-4 rounded-lg bg-slate-50 p-3 text-sm">
          <p>Utilizatorul nu va mai putea intra în cont și își va pierde locurile la meciurile viitoare.</p>
          <div className="mt-3 flex flex-wrap gap-2">
            <button
              type="button"
              className={dangerClass}
              disabled={pending}
              onClick={() => run(() => setUserActive(user.id, false))}
            >
              Confirmă dezactivarea
            </button>
            <button type="button" className={actionClass} disabled={pending} onClick={() => open('view')}>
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
    </article>
  )
}
