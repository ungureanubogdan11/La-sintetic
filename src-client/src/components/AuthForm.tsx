import { useState, type FormEvent, type InputHTMLAttributes } from 'react'
import { ApiError } from '../lib/api'
import { login, register, type Account } from '../lib/auth'

type Mode = 'login' | 'register'

const FIELD_ERRORS: Record<string, string> = {
  name: 'Numele este obligatoriu și poate avea cel mult 100 de caractere.',
  email: 'Adresa de e-mail nu este validă.',
  password: 'Parola trebuie să aibă cel puțin 8 caractere și cel mult 72 de octeți.',
}

function errorMessage(err: unknown): string {
  if (!(err instanceof ApiError)) return 'Serverul nu poate fi contactat.'
  switch (err.status) {
    case 400: {
      const fields = Object.keys((err.details as Record<string, string> | undefined) ?? {})
      return fields.map((f) => FIELD_ERRORS[f]).filter(Boolean).join(' ') || 'Datele nu sunt valide.'
    }
    case 401:
      return 'E-mail sau parolă greșită.'
    case 409:
      return 'Există deja un cont cu acest e-mail.'
    default:
      return 'A apărut o eroare. Încearcă din nou.'
  }
}

function Field({ label, ...input }: { label: string } & InputHTMLAttributes<HTMLInputElement>) {
  return (
    <label className="block text-sm font-medium">
      {label}
      <input
        required
        className="mt-1 block w-full rounded-lg border border-slate-300 px-3 py-2 font-normal focus:border-emerald-600 focus:outline-2 focus:outline-emerald-600/30"
        {...input}
      />
    </label>
  )
}

export default function AuthForm({ onSuccess }: { onSuccess: (account: Account) => void }) {
  const [mode, setMode] = useState<Mode>('login')
  const [error, setError] = useState<string | null>(null)
  const [pending, setPending] = useState(false)
  const isRegister = mode === 'register'

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const form = new FormData(event.currentTarget)
    const value = (name: string) => String(form.get(name) ?? '')

    setError(null)
    setPending(true)
    try {
      onSuccess(
        isRegister
          ? await register(value('name'), value('email'), value('password'))
          : await login(value('email'), value('password')),
      )
    } catch (err) {
      setError(errorMessage(err))
      setPending(false)
    }
  }

  function switchMode() {
    setMode(isRegister ? 'login' : 'register')
    setError(null)
  }

  return (
    <>
      <h2 className="text-lg font-semibold">{isRegister ? 'Cont nou' : 'Autentificare'}</h2>

      <form onSubmit={handleSubmit} className="mt-4 space-y-4">
        {isRegister && <Field label="Nume" name="name" autoComplete="name" maxLength={100} />}
        <Field label="E-mail" name="email" type="email" autoComplete="email" maxLength={255} />
        <Field
          label="Parolă"
          name="password"
          type="password"
          autoComplete={isRegister ? 'new-password' : 'current-password'}
          minLength={isRegister ? 8 : undefined}
        />

        {error && (
          <p role="alert" className="text-sm text-red-700">
            {error}
          </p>
        )}

        <button
          type="submit"
          disabled={pending}
          className="w-full rounded-lg bg-emerald-700 px-4 py-2 font-medium text-white hover:bg-emerald-800 disabled:opacity-60"
        >
          {isRegister ? 'Creează contul' : 'Intră în cont'}
        </button>
      </form>

      <p className="mt-4 text-sm text-slate-600">
        {isRegister ? 'Ai deja cont?' : 'Nu ai cont?'}{' '}
        <button
          type="button"
          onClick={switchMode}
          disabled={pending}
          className="font-medium text-emerald-700 underline"
        >
          {isRegister ? 'Autentifică-te' : 'Creează unul'}
        </button>
      </p>
    </>
  )
}
