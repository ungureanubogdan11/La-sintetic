import { apiDelete, apiGet, apiPatch, apiPutFile, ApiError } from './api'
import type { Account } from './auth'

export interface Profile {
  id: number
  name: string
  avatar_url: string | null
  created_at: string | null
  deactivated: boolean
}

export interface ProfileInput {
  name: string
  email: string
  is_public: boolean
  current_password?: string
}

export const MAX_PICTURE_BYTES = 5 * 1024 * 1024
export const PICTURE_TOO_LARGE = 'Fotografia poate avea cel mult 5 MB.'

export async function getProfile(id: number): Promise<Profile> {
  return (await apiGet<Profile>(`/api/users/${id}`)).data
}

export async function updateProfile(input: ProfileInput): Promise<Account> {
  return (await apiPatch<Account>('/api/users/me', input)).data
}

export async function uploadPicture(file: File): Promise<Account> {
  return (await apiPutFile<Account>('/api/users/me/avatar', file)).data
}

export async function removePicture(): Promise<Account> {
  return (await apiDelete<Account>('/api/users/me/avatar')).data
}

const FIELD_ERRORS: Record<string, string> = {
  name: 'Numele este obligatoriu și poate avea cel mult 100 de caractere.',
  email: 'Adresa de e-mail nu este validă.',
  current_password: 'Parola actuală nu este corectă.',
  new_password: 'Parola nouă trebuie să aibă cel puțin 8 caractere și cel mult 72 de octeți.',
}

const PICTURE_ERRORS: Record<string, string> = {
  'file must be at most 5 MB': PICTURE_TOO_LARGE,
  'picture must be a JPEG, PNG or WebP image': 'Fotografia trebuie să fie în format JPEG, PNG sau WebP.',
  'picture must have at most 25 megapixels': 'Fotografia poate avea cel mult 25 de megapixeli.',
}

export function profileErrorMessage(err: unknown): string {
  if (!(err instanceof ApiError)) return 'Serverul nu poate fi contactat.'
  switch (err.status) {
    case 400: {
      const fields = Object.keys((err.details as Record<string, string> | undefined) ?? {})
      return (
        fields.map((f) => FIELD_ERRORS[f]).filter(Boolean).join(' ') ||
        PICTURE_ERRORS[err.message] ||
        'Datele nu sunt valide.'
      )
    }
    case 401:
      return err.message.startsWith('this profile is private')
        ? 'Acest profil este privat. Intră în cont pentru a continua.'
        : 'Sesiunea a expirat. Intră din nou în cont.'
    case 403:
      return err.message === 'account is deactivated' ? 'Contul este dezactivat.' : 'Acest profil este privat.'
    case 404:
      return 'Utilizatorul nu există.'
    case 409:
      return 'Există deja un cont cu acest e-mail.'
    case 503:
      return 'Fotografiile nu sunt disponibile momentan. Încearcă mai târziu.'
    default:
      return 'A apărut o eroare. Încearcă din nou.'
  }
}
