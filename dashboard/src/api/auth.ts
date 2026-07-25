import { api, setToken } from './client'

export interface LoginResponse {
  data: {
    access_token: string
    refresh_token: string
    user: { id: string; email: string; role: string; is_active: boolean }
  }
}

export interface RegisterRequest {
  username: string
  email: string
  password: string
  full_name: string
}

export interface LoginRequest {
  username: string
  email?: string
  password: string
  mfa_code?: string
}

export async function login(credentials: LoginRequest): Promise<LoginResponse> {
  const res = await api<LoginResponse>('/auth/login', { method: 'POST', body: credentials })
  setToken(res.data.access_token)
  return res
}

export async function register(data: RegisterRequest) {
  return api('/auth/register', { method: 'POST', body: data })
}

export async function refreshToken(refreshToken: string) {
  const res = await api<LoginResponse>('/auth/refresh', {
    method: 'POST',
    body: { refresh_token: refreshToken },
  })
  setToken(res.data.access_token)
  return res
}

export async function getMe() {
  return api<{ data: { id: string; email: string; role: string } }>('/auth/me')
}

export async function logout() {
  try { await api('/auth/logout', { method: 'POST' }) } catch { /* ignore */ }
  setToken(null)
}
