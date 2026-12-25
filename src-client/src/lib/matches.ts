import { apiDelete, apiGet, apiPatch, apiPost, ApiError, type ApiSuccess } from './api'

export const PRIVATE_NAME = 'Anonim'

export interface Slots {
  total: number
  free: number
}

export type Position = 'goalkeeper' | 'field'

export interface MyRegistration {
  position: Position
  status: 'confirmed' | 'waitlisted'
  waitlist_place: number | null
}

export interface Participant extends MyRegistration {
  id: number
  user: { id: number; name: string; avatar_url: string | null } | null
}

export interface Match {
  id: number
  organizer: { id: number; name: string } | null
  venue: string
  city: string
  starts_at: string
  ends_at: string
  format: '5v5'
  total_price: number
  state: 'upcoming' | 'in_progress' | 'completed' | 'cancelled'
  slots: { goalkeeper: Slots; field: Slots }
  confirmed: number
  waitlisted: number
  cost_per_player: number | null
  cancelled_at: string | null
  cancel_reason: string | null
  my_registration: MyRegistration | null
}

export interface MatchInput {
  venue: string
  city: string
  starts_at: string
  ends_at: string
  total_price: number
}

export interface MatchFilters {
  q: string
  city: string
  date: string
  position: string
  available: boolean
  sort: string
  order: string
}

const PAGE_SIZE = 10

export function listMatches(filters: MatchFilters, page: number): Promise<ApiSuccess<Match[]>> {
  const params = new URLSearchParams({ page: String(page), page_size: String(PAGE_SIZE) })
  for (const [key, value] of Object.entries(filters)) {
    if (value) params.set(key, String(value))
  }
  return apiGet<Match[]>(`/api/matches?${params}`)
}

export function listAllMatches(filters: { q: string; state: string }, page: number): Promise<ApiSuccess<Match[]>> {
  const params = new URLSearchParams({ page: String(page), page_size: String(PAGE_SIZE), order: 'desc' })
  if (filters.q) params.set('q', filters.q)
  if (filters.state) params.set('state', filters.state)
  return apiGet<Match[]>(`/api/admin/matches?${params}`)
}

export function listMyMatches(page: number): Promise<ApiSuccess<Match[]>> {
  return apiGet<Match[]>(`/api/users/me/matches?page=${page}&page_size=${PAGE_SIZE}`)
}

export function listMySignUps(page: number): Promise<ApiSuccess<Match[]>> {
  return apiGet<Match[]>(`/api/users/me/registrations?page=${page}&page_size=${PAGE_SIZE}`)
}

export async function getMatch(id: number): Promise<Match> {
  return (await apiGet<Match>(`/api/matches/${id}`)).data
}

export async function listParticipants(matchId: number): Promise<Participant[]> {
  return (await apiGet<Participant[]>(`/api/matches/${matchId}/registrations`)).data
}

export function joinMatch(id: number, position: Position) {
  return apiPost<Participant>(`/api/matches/${id}/registrations`, { position })
}

export function withdrawFromMatch(id: number) {
  return apiDelete(`/api/matches/${id}/registrations/me`)
}

export function removePlayer(matchId: number, userId: number) {
  return apiDelete(`/api/matches/${matchId}/registrations/${userId}`)
}

export async function listCities(): Promise<string[]> {
  return (await apiGet<string[]>('/api/cities')).data
}

export function createMatch(input: MatchInput) {
  return apiPost<Match>('/api/matches', input)
}

export function updateMatch(id: number, input: MatchInput) {
  return apiPatch<Match>(`/api/matches/${id}`, input)
}

export function cancelMatch(id: number, reason: string) {
  return apiPost<Match>(`/api/matches/${id}/cancel`, { reason })
}

export function deleteMatch(id: number) {
  return apiDelete(`/api/matches/${id}`)
}

const FIELD_ERRORS: Record<string, string> = {
  venue: 'Terenul este obligatoriu și poate avea cel mult 150 de caractere.',
  city: 'Orașul este obligatoriu și poate avea cel mult 100 de caractere.',
  starts_at: 'Meciul trebuie să înceapă în viitor.',
  ends_at: 'Meciul poate dura cel mult 6 ore.',
  total_price: 'Prețul trebuie să fie între 1 și 10.000 de lei.',
  reason: 'Motivul poate avea cel mult 500 de caractere.',
}

export function matchErrorMessage(err: unknown): string {
  if (!(err instanceof ApiError)) return 'Serverul nu poate fi contactat.'
  switch (err.status) {
    case 400: {
      const fields = Object.keys((err.details as Record<string, string> | undefined) ?? {})
      return fields.map((f) => FIELD_ERRORS[f]).filter(Boolean).join(' ') || 'Datele nu sunt valide.'
    }
    case 401:
      return 'Sesiunea a expirat. Intră din nou în cont.'
    case 403:
      return 'Doar organizatorul poate modifica meciul.'
    case 404:
      return 'Meciul nu mai există.'
    case 409:
      return 'Meciul nu mai poate fi modificat. Reîncarcă pagina pentru starea actuală.'
    default:
      return 'A apărut o eroare. Încearcă din nou.'
  }
}

export function signUpErrorMessage(err: unknown): string {
  if (err instanceof ApiError && err.status === 409) {
    return 'Înscrierea nu s-a putut schimba. Starea meciului a fost actualizată.'
  }
  if (err instanceof ApiError && err.status === 404) {
    return 'Meciul nu mai există sau te-ai retras deja.'
  }
  return matchErrorMessage(err)
}
