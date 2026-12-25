import { apiGet, apiPost } from './api'
import { clearToken, setToken } from './token'

export interface Account {
  id: number
  name: string
  email: string
  role: 'member' | 'admin'
  avatar_url: string | null
  is_public: boolean
  created_at: string
}

interface Session {
  token: string
  expires_at: string
  user: Account
}

async function startSession(path: string, body: unknown): Promise<Account> {
  const { data } = await apiPost<Session>(path, body)
  setToken(data.token)
  return data.user
}

export function login(email: string, password: string): Promise<Account> {
  return startSession('/api/auth/login', { email, password })
}

export function register(name: string, email: string, password: string): Promise<Account> {
  return startSession('/api/auth/register', { name, email, password })
}

export function changePassword(current: string, next: string): Promise<Account> {
  return startSession('/api/auth/password', { current_password: current, new_password: next })
}

// The local token is dropped even when the server cannot be reached.
export async function logout(): Promise<void> {
  const revoked = apiPost<void>('/api/auth/logout')
  clearToken()
  await revoked.catch(() => undefined)
}

export async function fetchMe(): Promise<Account> {
  return (await apiGet<Account>('/api/auth/me')).data
}
