import { useEffect, useState } from 'react'
import type { ApiSuccess } from '../lib/api'
import type { Account } from '../lib/auth'
import { listUsers, userErrorMessage, type User, type UserFilters } from '../lib/users'
import Pager from './Pager'
import UserCard from './UserCard'

export default function UserResults({
  filters,
  account,
  onAccountChanged,
}: {
  filters: UserFilters
  account: Account
  onAccountChanged: (account: Account) => void
}) {
  const [page, setPage] = useState(1)
  const [result, setResult] = useState<ApiSuccess<User[]> | null>(null)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    let ignore = false
    listUsers(filters, page)
      .then((res) => {
        if (ignore) return
        setResult(res)
        setError(null)
      })
      .catch((err: unknown) => {
        if (!ignore) setError(userErrorMessage(err))
      })
    return () => {
      ignore = true
    }
  }, [filters, page])

  function handleUpdated(updated: User) {
    setResult((r) => r && { ...r, data: r.data.map((u) => (u.id === updated.id ? updated : u)) })
    if (updated.id === account.id) onAccountChanged(updated)
  }

  if (error) {
    return (
      <p role="alert" className="text-sm text-red-700">
        {error}
      </p>
    )
  }
  if (!result) return <p className="text-sm text-slate-500">Se încarcă…</p>
  if (result.data.length === 0) {
    return <p className="text-sm text-slate-500">Niciun utilizator nu corespunde filtrelor.</p>
  }
  return (
    <div className="space-y-4">
      {result.data.map((user) => (
        <UserCard key={user.id} user={user} isSelf={user.id === account.id} onUpdated={handleUpdated} />
      ))}
      <Pager page={page} meta={result.meta} onPage={setPage} />
    </div>
  )
}
