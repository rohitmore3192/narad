import { api } from './client'

export async function getHealth() {
  return api<{ status: string; version: string }>('/health')
}

export async function getSystemHealth() {
  return api('/monitoring/health')
}

export async function getAlerts(params?: { status?: string; severity?: string }) {
  const qs = new URLSearchParams()
  if (params?.status) qs.set('status', params.status)
  if (params?.severity) qs.set('severity', params.severity)
  const query = qs.toString()
  return api(`/alerts${query ? `?${query}` : ''}`)
}

export async function getDashboardSummary() {
  return api('/monitoring/dashboard')
}
