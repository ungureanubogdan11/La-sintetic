import { apiGet, apiPatch, apiPost, ApiError, type ApiSuccess } from './api'
import type { Account } from './auth'

export interface User extends Account {
  deactivated_at: string | null
}

export interface UserFilters {
  q: string
  role: string
  active: string
  sort: string
  order: string
}

export interface UserInput {
  name: string
  email: string
  role?: Account['role']
}

const PAGE_SIZE = 10

export function listUsers(filters: UserFilters, page: number): Promise<ApiSuccess<User[]>> {
  const params = new URLSearchParams({ page: String(page), page_size: String(PAGE_SIZE) })
  for (const [key, value] of Object.entries(filters)) {
    if (value) params.set(key, value)
  }
  return apiGet<User[]>(`/api/admin/users?${params}`)
}

export async function updateUser(id: number, input: UserInput): Promise<User> {
  return (await apiPatch<User>(`/api/admin/users/${id}`, input)).data
}

export async function setUserActive(id: number, active: boolean): Promise<User> {
  const action = active ? 'reactivate' : 'deactivate'
  return (await apiPost<User>(`/api/admin/users/${id}/${action}`)).data
}

const CONFLICTS: Record<string, string> = {
  'email is already registered': 'Există deja un cont cu acest e-mail.',
  'at least one active admin must remain': 'Trebuie să rămână cel puțin un administrator activ.',
  'user still organizes upcoming matches, cancel or delete them first':
    'Utilizatorul organizează meciuri viitoare. Anulează-le sau șterge-le întâi.',
}

const FIELD_ERRORS: Record<string, string> = {
  name: 'Numele este obligatoriu și poate avea cel mult 100 de caractere.',
  email: 'Adresa de e-mail nu este validă.',
}

export function userErrorMessage(err: unknown): string {
  if (!(err instanceof ApiError)) return 'Serverul nu poate fi contactat.'
  switch (err.status) {
    case 400: {
      const fields = Object.keys((err.details as Record<string, string> | undefined) ?? {})
      return fields.map((f) => FIELD_ERRORS[f]).filter(Boolean).join(' ') || 'Datele nu sunt valide.'
    }
    case 401:
      return 'Sesiunea a expirat. Intră din nou în cont.'
    case 403:
      return 'Doar administratorii au acces la această pagină.'
    case 404:
      return 'Utilizatorul nu există.'
    case 409:
      return CONFLICTS[err.message] ?? 'Contul s-a schimbat între timp. Reîncarcă pagina.'
    default:
      return 'A apărut o eroare. Încearcă din nou.'
  }
}
