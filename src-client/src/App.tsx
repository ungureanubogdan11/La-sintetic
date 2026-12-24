import { useEffect, useState } from 'react'
import AccountPanel from './components/AccountPanel'
import AuthForm from './components/AuthForm'
import { ApiError } from './lib/api'
import { fetchMe, logout, type Account } from './lib/auth'
import { clearToken, getToken } from './lib/token'

type State =
  | { kind: 'loading' }
  | { kind: 'guest' }
  | { kind: 'member'; account: Account }
  | { kind: 'error' }

export default function App() {
  const [state, setState] = useState<State>(() => ({ kind: getToken() ? 'loading' : 'guest' }))

  // Restore the session after a page reload. Only a 401 means the token is no longer good.
  useEffect(() => {
    if (!getToken()) return
    fetchMe()
      .then((account) => setState({ kind: 'member', account }))
      .catch((err: unknown) => {
        if (err instanceof ApiError && err.status === 401) {
          clearToken()
          setState({ kind: 'guest' })
        } else {
          setState({ kind: 'error' })
        }
      })
  }, [])

  function handleLogout() {
    void logout()
    setState({ kind: 'guest' })
  }

  return (
    <main className="flex min-h-screen items-center justify-center bg-slate-50 p-6 text-slate-800">
      <div className="w-full max-w-sm">
        <h1 className="text-2xl font-semibold text-emerald-700">La Sintetic</h1>
        <p className="mt-1 text-sm text-slate-500">
          Organizarea meciurilor de fotbal pe teren sintetic
        </p>

        <section className="mt-6 rounded-2xl border border-slate-200 bg-white p-6 shadow-sm">
          {state.kind === 'loading' && <p className="text-sm text-slate-500">Se încarcă…</p>}
          {state.kind === 'error' && (
            <p role="alert" className="text-sm text-red-700">
              Serverul nu poate fi contactat. Reîncarcă pagina.
            </p>
          )}
          {state.kind === 'guest' && (
            <AuthForm onSuccess={(account) => setState({ kind: 'member', account })} />
          )}
          {state.kind === 'member' && (
            <AccountPanel account={state.account} onLogout={handleLogout} />
          )}
        </section>
      </div>
    </main>
  )
}
