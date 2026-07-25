import { api } from './client'

export interface Connection {
  id: string
  source_id: string
  source_type: string
  destination_id: string
  destination_type: string
  protocol: string
  port: number
  status: string
  latency_ms: number
  encryption: string
  created_at: string
}

export async function listConnections(params?: { page?: number; limit?: number }) {
  const qs = new URLSearchParams()
  if (params?.page) qs.set('page', String(params.page))
  if (params?.limit) qs.set('limit', String(params.limit))
  const query = qs.toString()
  return api<{ data: Connection[]; total: number }>(`/connections${query ? `?${query}` : ''}`)
}

export async function createConnection(data: Record<string, unknown>) {
  return api<{ data: Connection }>('/connections', { method: 'POST', body: data })
}

export async function deleteConnection(id: string) {
  return api(`/connections/${id}`, { method: 'DELETE' })
}

export async function testConnection(id: string) {
  return api<{ data: { success: boolean; latency_ms: number } }>(`/connections/${id}/test`, { method: 'POST' })
}
