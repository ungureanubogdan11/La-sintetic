import { useEffect, useState } from 'react'
import AccountPanel from './components/AccountPanel'
import AdminPanel, { type AdminTab } from './components/AdminPanel'
import AuthForm from './components/AuthForm'
import MatchBrowser from './components/MatchBrowser'
import MatchForm from './components/MatchForm'
import MatchResults from './components/MatchResults'
import { ApiError } from './lib/api'
import { fetchMe, logout, type Account } from './lib/auth'
import { listMyMatches, listMySignUps, type Match } from './lib/matches'
import { clearToken, getToken } from './lib/token'

type Session =
  | { kind: 'loading' }
  | { kind: 'guest' }
  | { kind: 'member'; account: Account }
  | { kind: 'error' }

type View = 'browse' | 'mine' | 'signups' | 'admin' | 'account' | 'form'

export default function App() {
  const [session, setSession] = useState<Session>(() => ({
    kind: getToken() ? 'loading' : 'guest',
  }))
  const [view, setView] = useState<View>('browse')
  const [editing, setEditing] = useState<Match | undefined>()
  const [formOrigin, setFormOrigin] = useState<View>('mine')
  const [adminTab, setAdminTab] = useState<AdminTab>('users')
  const account = session.kind === 'member' ? session.account : null

  // Restore the session after a page reload. Only a 401 means the token is no longer good.
  useEffect(() => {
    if (!getToken()) return
    fetchMe()
      .then((account) => setSession({ kind: 'member', account }))
      .catch((err: unknown) => {
        if (err instanceof ApiError && err.status === 401) {
          clearToken()
          setSession({ kind: 'guest' })
        } else {
          setSession({ kind: 'error' })
        }
      })
  }, [])

  function handleLogin(account: Account) {
    setSession({ kind: 'member', account })
    setView('browse')
  }

  function handleLogout() {
    void logout()
    setSession({ kind: 'guest' })
    setView('browse')
  }

  function openForm(match?: Match) {
    setEditing(match)
    setFormOrigin(match ? view : 'mine')
    setView('form')
  }

  function openLogin() {
    setView('account')
  }

  function navButton(target: View, label: string) {
    const active = view === target
    return (
      <button
        type="button"
        aria-current={active ? 'page' : undefined}
        onClick={() => (target === 'form' ? openForm() : setView(target))}
        className={`rounded-lg px-3 py-1.5 text-sm font-medium ${
          active ? 'bg-emerald-700 text-white' : 'hover:bg-slate-200'
        }`}
      >
        {label}
      </button>
    )
  }

  return (
    <div className="min-h-screen bg-slate-50 text-slate-800">
      <header className="mx-auto max-w-3xl px-4 pt-8 sm:px-6">
        <h1 className="text-2xl font-semibold text-emerald-700">La Sintetic</h1>
        <p className="mt-1 text-sm text-slate-500">
          Organizarea meciurilor de fotbal pe teren sintetic
        </p>
        <nav className="mt-4 flex flex-wrap gap-1" aria-label="Navigare">
          {navButton('browse', 'Meciuri')}
          {account && navButton('signups', 'Înscrierile mele')}
          {account && navButton('mine', 'Meciurile mele')}
          {account && navButton('form', 'Meci nou')}
          {account?.role === 'admin' && navButton('admin', 'Administrare')}
          {session.kind !== 'loading' && navButton('account', account ? 'Contul meu' : 'Intră în cont')}
        </nav>
      </header>

      <main className="mx-auto max-w-3xl px-4 py-8 sm:px-6">
        {view === 'browse' && (
          <MatchBrowser account={account} onEdit={openForm} onLogin={openLogin} />
        )}

        {view === 'signups' && account && (
          <>
            <h2 className="mb-4 text-lg font-semibold">Înscrierile mele</h2>
            <MatchResults
              load={listMySignUps}
              emptyText="Nu ești pe lista niciunui meci."
              account={account}
              onEdit={openForm}
              onLogin={openLogin}
            />
          </>
        )}

        {view === 'mine' && account && (
          <>
            <h2 className="mb-4 text-lg font-semibold">Meciurile mele</h2>
            <MatchResults
              load={listMyMatches}
              emptyText="Nu ai organizat încă niciun meci."
              account={account}
              onEdit={openForm}
              onLogin={openLogin}
            />
          </>
        )}

        {view === 'admin' && account?.role === 'admin' && (
          <AdminPanel
            tab={adminTab}
            onTab={setAdminTab}
            account={account}
            onAccountChanged={(account) => setSession({ kind: 'member', account })}
            onEdit={openForm}
            onLogin={openLogin}
          />
        )}

        {view === 'form' && account && (
          <MatchForm
            key={editing?.id ?? 'new'}
            match={editing}
            onDone={() => setView(formOrigin)}
            onCancel={() => setView(formOrigin)}
          />
        )}

        {view === 'account' && (
          <section className="mx-auto max-w-sm rounded-2xl border border-slate-200 bg-white p-6 shadow-sm">
            {session.kind === 'error' && (
              <p role="alert" className="text-sm text-red-700">
                Serverul nu poate fi contactat. Reîncarcă pagina.
              </p>
            )}
            {session.kind === 'guest' && <AuthForm onSuccess={handleLogin} />}
            {account && (
              <AccountPanel
                account={account}
                onChanged={(account) => setSession({ kind: 'member', account })}
                onLogout={handleLogout}
              />
            )}
          </section>
        )}
      </main>
    </div>
  )
}
