import { api } from './client'

export interface Server {
  id: string
  name: string
  ip_address: string
  os: string
  cpu_cores: number
  ram_gb: number
  disk_gb: number
  status: string
  environment: string
  agent_version?: string
  last_heartbeat?: string
  created_at: string
  updated_at: string
}

export interface ServerListResponse {
  data: Server[]
  meta: { page: number; page_size: number; total: number; total_pages: number }
}

export async function listServers(params?: { page?: number; limit?: number; status?: string; env?: string }) {
  const qs = new URLSearchParams()
  if (params?.page) qs.set('page', String(params.page))
  if (params?.limit) qs.set('limit', String(params.limit))
  if (params?.status) qs.set('status', params.status)
  if (params?.env) qs.set('environment', params.env)
  const query = qs.toString()
  return api<ServerListResponse>(`/servers${query ? `?${query}` : ''}`)
}

export async function getServer(id: string) {
  return api<{ data: Server }>(`/servers/${id}`)
}

export async function createServer(data: Omit<Server, 'id' | 'created_at' | 'updated_at'>) {
  return api<{ data: Server }>('/servers', { method: 'POST', body: data })
}

export async function updateServer(id: string, data: Partial<Server>) {
  return api<{ data: Server }>(`/servers/${id}`, { method: 'PUT', body: data })
}

export async function deleteServer(id: string) {
  return api(`/servers/${id}`, { method: 'DELETE' })
}

export async function getServerHealth(id: string) {
  return api<{ data: { status: string; health_score: number; cpu_usage: number; ram_usage: number; disk_usage: number } }>(`/servers/${id}/health`)
}
