import { useEffect, useState } from 'react'
import type { ApiSuccess } from '../lib/api'
import type { Account } from '../lib/auth'
import { matchErrorMessage, type Match } from '../lib/matches'
import MatchCard from './MatchCard'
import Pager from './Pager'

export default function MatchResults({
  load,
  emptyText,
  account,
  onEdit,
  onChanged,
  onLogin,
}: {
  load: (page: number) => Promise<ApiSuccess<Match[]>>
  emptyText: string
  account: Account | null
  onEdit: (match: Match) => void
  onChanged?: () => void
  onLogin: () => void
}) {
  const [page, setPage] = useState(1)
  const [version, setVersion] = useState(0)
  const [result, setResult] = useState<ApiSuccess<Match[]> | null>(null)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    let ignore = false
    load(page)
      .then((res) => {
        if (ignore) return
        const lastPage = Math.max(1, res.meta?.total_pages ?? 1)
        if (page > lastPage) {
          setPage(lastPage)
          return
        }
        setResult(res)
        setError(null)
      })
      .catch((err: unknown) => {
        if (!ignore) setError(matchErrorMessage(err))
      })
    return () => {
      ignore = true
    }
  }, [load, page, version])

  if (error) {
    return (
      <p role="alert" className="text-sm text-red-700">
        {error}
      </p>
    )
  }
  if (!result) return <p className="text-sm text-slate-500">Se încarcă…</p>
  if (result.data.length === 0) return <p className="text-sm text-slate-500">{emptyText}</p>

  return (
    <div className="space-y-4">
      {result.data.map((match) => (
        <MatchCard
          key={match.id}
          match={match}
          account={account}
          onEdit={onEdit}
          onChanged={() => {
            setVersion((v) => v + 1)
            onChanged?.()
          }}
          onUpdated={(updated) =>
            setResult((r) => r && { ...r, data: r.data.map((m) => (m.id === updated.id ? updated : m)) })
          }
          onLogin={onLogin}
        />
      ))}
      <Pager page={page} meta={result.meta} onPage={setPage} />
    </div>
  )
}
