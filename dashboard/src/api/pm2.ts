const BASE = '/api/v2/pm2'

export interface Pm2Process {
  id: number
  server_id: string
  pm2_internal_id: number
  name: string
  namespace: string
  status: 'online' | 'stopping' | 'stopped' | 'launching' | 'errored' | 'unknown'
  pid: number | null
  cpu_percent: number
  memory_mb: number
  uptime_seconds: number
  restarts: number
  unstable_restarts: number
  exec_mode: string
  instances: number
  node_version: string
  script_path: string
  exec_interpreter: string
  watch_enabled: boolean
  env_vars: Record<string, string>
  last_synced_at: string
}

export interface Pm2LogEntry {
  id: number
  server_id: string
  pm2_process_name: string
  stream: string
  message: string
  created_at: string
}

export interface Pm2Summary {
  total: number
  online?: number
  stopped?: number
  errored?: number
}

async function fetchV2<T>(path: string, opts?: RequestInit): Promise<T> {
  const token = localStorage.getItem('narad_token')
  const headers: Record<string, string> = { 'Content-Type': 'application/json' }
  if (token) headers['Authorization'] = `Bearer ${token}`

  const res = await fetch(`http://localhost:8080${path}`, {
    method: opts?.method || 'GET',
    headers,
    body: opts?.body,
  })

  if (!res.ok) {
    const err = await res.json().catch(() => ({ error: res.statusText }))
    throw new Error(err.error || `HTTP ${res.status}`)
  }

  return res.json()
}

export async function listPm2Processes(params?: {
  server_id?: string
  status?: string
  search?: string
  limit?: number
}) {
  const qs = new URLSearchParams()
  if (params?.server_id) qs.set('server_id', params.server_id)
  if (params?.status) qs.set('status', params.status)
  if (params?.search) qs.set('search', params.search)
  if (params?.limit) qs.set('limit', String(params.limit))
  return fetchV2<{ data: Pm2Process[]; count: number }>(`${BASE}/processes?${qs}`)
}

export async function getPm2Process(id: number) {
  return fetchV2<{ data: Pm2Process }>(`${BASE}/processes/${id}`)
}

export async function startPm2Process(id: number) {
  return fetchV2<{ message: string }>(`${BASE}/processes/${id}/start`, { method: 'POST' })
}

export async function stopPm2Process(id: number) {
  return fetchV2<{ message: string }>(`${BASE}/processes/${id}/stop`, { method: 'POST' })
}

export async function restartPm2Process(id: number) {
  return fetchV2<{ message: string }>(`${BASE}/processes/${id}/restart`, { method: 'POST' })
}

export async function deletePm2Process(id: number) {
  return fetchV2<{ message: string }>(`${BASE}/processes/${id}`, { method: 'DELETE' })
}

export async function scalePm2Process(id: number, instances: number) {
  return fetchV2<{ message: string }>(`${BASE}/processes/${id}/scale`, {
    method: 'POST',
    body: JSON.stringify({ instances }),
  })
}

export async function getPm2Logs(id: number, limit?: number) {
  const qs = limit ? `?limit=${limit}` : ''
  return fetchV2<{ data: Pm2LogEntry[] }>(`${BASE}/processes/${id}/logs${qs}`)
}

export async function getPm2Summary() {
  return fetchV2<{ data: Pm2Summary }>(`${BASE}/summary`)
}
