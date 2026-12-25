import { useRef, useState, type ChangeEvent, type FormEvent, type ReactNode } from 'react'
import { changePassword, type Account } from '../lib/auth'
import {
  MAX_PICTURE_BYTES,
  PICTURE_TOO_LARGE,
  profileErrorMessage,
  removePicture,
  updateProfile,
  uploadPicture,
} from '../lib/profile'
import Avatar from './Avatar'
import { actionClass } from './buttons'
import Field from './Field'

function useSave() {
  const [pending, setPending] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [saved, setSaved] = useState<string | null>(null)

  async function run(action: () => Promise<void>, message: string) {
    setError(null)
    setSaved(null)
    setPending(true)
    try {
      await action()
      setSaved(message)
    } catch (err) {
      setError(profileErrorMessage(err))
    } finally {
      setPending(false)
    }
  }

  const status = (
    <>
      {error && (
        <p role="alert" className="text-sm text-red-700">
          {error}
        </p>
      )}
      <p role="status" className="text-sm text-emerald-700 empty:hidden">
        {saved}
      </p>
    </>
  )
  return { pending, run, setError, status }
}

function Section({ title, children }: { title: string; children: ReactNode }) {
  return (
    <section className="mt-6 border-t border-slate-200 pt-5">
      <h3 className="mb-3 font-medium">{title}</h3>
      {children}
    </section>
  )
}

type Props = { account: Account; onChanged: (account: Account) => void }

function Picture({ account, onChanged }: Props) {
  const input = useRef<HTMLInputElement>(null)
  const { pending, run, setError, status } = useSave()

  function upload(event: ChangeEvent<HTMLInputElement>) {
    const file = event.currentTarget.files?.[0]
    event.currentTarget.value = ''
    if (!file) return
    if (file.size > MAX_PICTURE_BYTES) {
      setError(PICTURE_TOO_LARGE)
      return
    }
    void run(async () => onChanged(await uploadPicture(file)), 'Fotografia a fost salvată.')
  }

  return (
    <div className="mt-4 space-y-3">
      <div className="flex items-center gap-4">
        <Avatar name={account.name} url={account.avatar_url} size="lg" />
        <div className="flex flex-wrap gap-2">
          <input
            ref={input}
            type="file"
            hidden
            aria-label="Fotografie de profil"
            accept="image/jpeg,image/png,image/webp"
            onChange={upload}
          />
          <button type="button" className={actionClass} disabled={pending} onClick={() => input.current?.click()}>
            {account.avatar_url ? 'Schimbă fotografia' : 'Adaugă o fotografie'}
          </button>
          {account.avatar_url && (
            <button
              type="button"
              className={actionClass}
              disabled={pending}
              onClick={() => run(async () => onChanged(await removePicture()), 'Fotografia a fost ștearsă.')}
            >
              Șterge
            </button>
          )}
        </div>
      </div>
      {status}
    </div>
  )
}

function ProfileForm({ account, onChanged }: Props) {
  const [email, setEmail] = useState(account.email)
  const { pending, run, status } = useSave()
  const emailChanged = email.trim().toLowerCase() !== account.email

  function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const form = new FormData(event.currentTarget)
    void run(async () => {
      const updated = await updateProfile({
        name: String(form.get('name')),
        email: email.trim(),
        is_public: form.get('visibility') === 'public',
        ...(emailChanged && { current_password: String(form.get('current_password')) }),
      })
      setEmail(updated.email)
      onChanged(updated)
    }, 'Profilul a fost salvat.')
  }

  return (
    <form onSubmit={save} className="space-y-4">
      <Field label="Nume" name="name" autoComplete="name" defaultValue={account.name} maxLength={100} />
      <Field
        label="E-mail"
        name="email"
        type="email"
        autoComplete="email"
        value={email}
        onChange={(e) => setEmail(e.target.value)}
        maxLength={255}
      />
      {emailChanged && (
        <Field
          label="Parola actuală, pentru a schimba e-mailul"
          name="current_password"
          type="password"
          autoComplete="current-password"
        />
      )}
      <fieldset className="space-y-2 text-sm">
        <legend className="mb-1 font-medium">Cine îți vede profilul</legend>
        <label className="flex items-start gap-2">
          <input
            type="radio"
            name="visibility"
            value="public"
            defaultChecked={account.is_public}
            className="mt-0.5 accent-emerald-700"
          />
          Public: oricine
        </label>
        <label className="flex items-start gap-2">
          <input
            type="radio"
            name="visibility"
            value="private"
            defaultChecked={!account.is_public}
            className="mt-0.5 accent-emerald-700"
          />
          Privat: doar colegii confirmați la un meci comun și administratorii. Ceilalți te văd ca „Anonim”.
        </label>
      </fieldset>
      {status}
      <button type="submit" className={actionClass} disabled={pending}>
        Salvează
      </button>
    </form>
  )
}

function PasswordForm() {
  const { pending, run, status } = useSave()

  function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const element = event.currentTarget
    const form = new FormData(element)
    void run(async () => {
      await changePassword(String(form.get('current')), String(form.get('new')))
      element.reset()
    }, 'Parola a fost schimbată. Celelalte dispozitive au fost deconectate.')
  }

  return (
    <form onSubmit={save} className="space-y-4">
      <Field label="Parola actuală" name="current" type="password" autoComplete="current-password" />
      <Field label="Parola nouă" name="new" type="password" autoComplete="new-password" minLength={8} />
      {status}
      <button type="submit" className={actionClass} disabled={pending}>
        Schimbă parola
      </button>
    </form>
  )
}

export default function AccountPanel({ account, onChanged, onLogout }: Props & { onLogout: () => void }) {
  return (
    <>
      <h2 className="text-lg font-semibold">Contul meu</h2>
      <p className="mt-1 text-sm text-slate-500">
        {account.role === 'admin' ? 'Administrator' : 'Membru'} din{' '}
        {new Date(account.created_at).toLocaleDateString('ro-RO')}
      </p>
      <Picture account={account} onChanged={onChanged} />
      <Section title="Profil">
        <ProfileForm account={account} onChanged={onChanged} />
      </Section>
      <Section title="Parolă">
        <PasswordForm />
      </Section>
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
