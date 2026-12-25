import { useEffect, useRef, useState } from 'react'
import { ApiError } from '../lib/api'
import { getProfile, profileErrorMessage, type Profile } from '../lib/profile'
import Avatar from './Avatar'
import { actionClass } from './buttons'

export default function ProfileDialog({
  userId,
  onClose,
  onLogin,
}: {
  userId: number
  onClose: () => void
  onLogin: () => void
}) {
  const dialog = useRef<HTMLDialogElement>(null)
  const [profile, setProfile] = useState<Profile | null>(null)
  const [error, setError] = useState<unknown>(null)

  useEffect(() => {
    dialog.current?.showModal()
  }, [])

  useEffect(() => {
    let ignore = false
    getProfile(userId)
      .then((p) => {
        if (!ignore) setProfile(p)
      })
      .catch((err: unknown) => {
        if (!ignore) setError(err)
      })
    return () => {
      ignore = true
    }
  }, [userId])

  return (
    <dialog
      ref={dialog}
      onClose={onClose}
      aria-label="Profilul jucătorului"
      className="m-auto w-80 max-w-[calc(100vw-2rem)] rounded-2xl border border-slate-200 bg-white p-6 text-center text-slate-800 shadow-lg backdrop:bg-[#0f172a80]"
    >
      {profile && (
        <>
          <div className="flex justify-center">
            <Avatar name={profile.name} url={profile.avatar_url} size="lg" />
          </div>
          <h2 className="mt-3 text-lg font-semibold break-words">{profile.name}</h2>
          <p className="mt-1 text-sm text-slate-500">
            {profile.created_at
              ? `Membru din ${new Date(profile.created_at).toLocaleDateString('ro-RO')}`
              : 'Cont dezactivat'}
          </p>
        </>
      )}
      {error !== null && (
        <p role="alert" className="text-sm text-red-700">
          {profileErrorMessage(error)}
        </p>
      )}
      {!profile && error === null && <p className="text-sm text-slate-500">Se încarcă…</p>}
      <div className="mt-5 flex justify-center gap-2">
        {error instanceof ApiError && error.status === 401 && (
          <button type="button" className={actionClass} onClick={onLogin}>
            Intră în cont
          </button>
        )}
        <button type="button" className={actionClass} onClick={() => dialog.current?.close()}>
          Închide
        </button>
      </div>
    </dialog>
  )
}
