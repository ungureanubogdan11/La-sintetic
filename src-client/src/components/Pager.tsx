import type { PageMeta } from '../lib/api'

const pageButtonClass =
  'rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-sm font-medium hover:bg-slate-50 disabled:opacity-50'

export default function Pager({
  page,
  meta,
  onPage,
}: {
  page: number
  meta: PageMeta | undefined
  onPage: (page: number) => void
}) {
  const totalPages = meta?.total_pages ?? 1
  if (totalPages <= 1) return null
  return (
    <nav className="flex items-center justify-between" aria-label="Pagini">
      <button type="button" className={pageButtonClass} disabled={page <= 1} onClick={() => onPage(page - 1)}>
        Înapoi
      </button>
      <span className="text-sm text-slate-500">
        Pagina {page} din {totalPages}
      </span>
      <button
        type="button"
        className={pageButtonClass}
        disabled={page >= totalPages}
        onClick={() => onPage(page + 1)}
      >
        Înainte
      </button>
    </nav>
  )
}
