import { api } from './client'

export interface Software {
  id: string
  server_id: string
  name: string
  version: string
  process_name: string
  status: string
  install_path: string
  health_url?: string
}

export async function listSoftware(params?: { page?: number; limit?: number; server_id?: string }) {
  const qs = new URLSearchParams()
  if (params?.page) qs.set('page', String(params.page))
  if (params?.limit) qs.set('limit', String(params.limit))
  if (params?.server_id) qs.set('server_id', params.server_id)
  const query = qs.toString()
  return api<{ data: Software[]; total: number }>(`/software${query ? `?${query}` : ''}`)
}

export async function createSoftware(serverId: string, data: Record<string, unknown>) {
  return api<{ data: Software }>(`/servers/${serverId}/software`, { method: 'POST', body: data })
}
