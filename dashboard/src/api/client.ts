const BASE = '/api/v1'

let token: string | null = localStorage.getItem('narad_token')

export function setToken(t: string | null) {
  token = t
  if (t) localStorage.setItem('narad_token', t)
  else localStorage.removeItem('narad_token')
}

export function getToken() { return token }

interface RequestOptions {
  method?: string
  body?: unknown
  headers?: Record<string, string>
}

export async function api<T = unknown>(path: string, opts: RequestOptions = {}): Promise<T> {
  const headers: Record<string, string> = {
    'Content-Type': 'application/json',
    ...opts.headers,
  }
  if (token) headers['Authorization'] = `Bearer ${token}`

  const res = await fetch(`${BASE}${path}`, {
    method: opts.method || 'GET',
    headers,
    body: opts.body ? JSON.stringify(opts.body) : undefined,
  })

  if (!res.ok) {
    if (res.status === 401) {
      localStorage.removeItem('narad_token')
      localStorage.removeItem('narad_user')
      window.location.href = '/login'
      throw new Error('Session expired. Please login again.')
    }
    const err = await res.json().catch(() => ({ error: res.statusText }))
    throw new Error(err.error || err.message || `HTTP ${res.status}`)
  }

  return res.json()
}
