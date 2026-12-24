import type { Account } from '../lib/auth'

const ROLES: Record<Account['role'], string> = { member: 'Membru', admin: 'Administrator' }

export default function AccountPanel({
  account,
  onLogout,
}: {
  account: Account
  onLogout: () => void
}) {
  const rows = [
    ['Nume', account.name],
    ['E-mail', account.email],
    ['Rol', ROLES[account.role]],
    ['Profil', account.is_public ? 'Public' : 'Privat'],
    ['Membru din', new Date(account.created_at).toLocaleDateString('ro-RO')],
  ]

  return (
    <>
      <h2 className="text-lg font-semibold">Contul meu</h2>
      <dl className="mt-4 space-y-2 text-sm">
        {rows.map(([label, value]) => (
          <div key={label} className="flex justify-between gap-4">
            <dt className="shrink-0 text-slate-500">{label}</dt>
            <dd className="min-w-0 text-right break-words">{value}</dd>
          </div>
        ))}
      </dl>
      <button
        type="button"
        onClick={onLogout}
        className="mt-6 w-full rounded-lg border border-slate-300 px-4 py-2 font-medium hover:bg-slate-50"
      >
        Ieși din cont
      </button>
    </>
  )
}
