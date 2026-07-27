import { useState } from 'react'
import { motion } from 'framer-motion'
import { BellRing, Loader2, AlertTriangle } from 'lucide-react'
import { useQuery } from '@tanstack/react-query'
import { getAlerts } from '../api/monitoring'

interface Alert {
  id: string; alert_type?: string; severity: string; source: string; message: string
  acknowledged: boolean; status?: string; created_at: string
}

export function AlertsPage() {
  const [severityFilter, setSeverityFilter] = useState('')
  const [statusFilter, setStatusFilter] = useState('')
  const [showForm, setShowForm] = useState(false)
  const [form, setForm] = useState({ name: '', metric: 'cpu_percent', threshold: 90, severity: 'critical' })

  const { data, isLoading, error } = useQuery({
    queryKey: ['alerts', severityFilter, statusFilter],
    queryFn: () => getAlerts({ severity: severityFilter || undefined, status: statusFilter || undefined }),
  })

  const alerts = (data as any)?.data || (data as any)?.alerts || []
  const active = alerts.filter((a: Alert) => !a.acknowledged).length

  return (
    <div>
      <div className="flex items-center justify-between mb-6">
        <h1 className="text-2xl font-bold text-white">Alerts</h1>
        <button onClick={() => setShowForm(true)} className="px-4 py-2 bg-blue-600 text-white rounded-lg text-sm hover:bg-blue-700"><BellRing size={14} className="inline mr-1" />+ Alert Rule</button>
      </div>

      {showForm && (
        <div className="glass rounded-xl border border-white/5 p-6 mb-6">
          <h3 className="text-white font-medium mb-4">New Alert Rule</h3>
          <div className="grid grid-cols-2 gap-4">
            <input value={form.name} onChange={e => setForm({...form, name: e.target.value})} placeholder="Rule name" className="bg-gray-800 border border-gray-700 rounded-lg px-3 py-2 text-gray-200 text-sm" />
            <select value={form.metric} onChange={e => setForm({...form, metric: e.target.value})} className="bg-gray-800 border border-gray-700 rounded-lg px-3 py-2 text-gray-200 text-sm">
              <option value="cpu_percent">CPU %</option><option value="ram_percent">RAM %</option><option value="disk_percent">Disk %</option><option value="service_status">Service Status</option>
            </select>
            <input type="number" value={form.threshold} onChange={e => setForm({...form, threshold: +e.target.value})} placeholder="Threshold" className="bg-gray-800 border border-gray-700 rounded-lg px-3 py-2 text-gray-200 text-sm" />
            <select value={form.severity} onChange={e => setForm({...form, severity: e.target.value})} className="bg-gray-800 border border-gray-700 rounded-lg px-3 py-2 text-gray-200 text-sm">
              <option value="critical">Critical</option><option value="warning">Warning</option><option value="info">Info</option>
            </select>
          </div>
          <div className="flex gap-2 mt-4">
            <button disabled={!form.name} className="px-4 py-2 bg-blue-600 hover:bg-blue-700 disabled:opacity-50 text-white rounded-lg text-sm">Create</button>
            <button onClick={() => setShowForm(false)} className="px-4 py-2 bg-gray-700 hover:bg-gray-600 text-gray-300 rounded-lg text-sm">Cancel</button>
          </div>
        </div>
      )}

      <div className="grid grid-cols-1 md:grid-cols-3 gap-4 mb-6">
        {[
          { label: 'Active', value: isLoading ? '...' : active, color: 'text-red-400' },
          { label: 'Acknowledged', value: isLoading ? '...' : alerts.filter((a: Alert) => a.acknowledged && a.status !== 'resolved').length, color: 'text-yellow-400' },
          { label: 'Total', value: isLoading ? '...' : alerts.length, color: 'text-blue-400' },
        ].map(m => (
          <motion.div key={m.label} initial={{ opacity: 0, y: 10 }} animate={{ opacity: 1, y: 0 }} className="glass-card p-4">
            <div className="text-sm text-gray-500">{m.label}</div>
            <div className={`text-2xl font-bold mt-1 ${m.color}`}>{m.value}</div>
          </motion.div>
        ))}
      </div>

      <div className="glass-card overflow-hidden">
        <div className="p-3 border-b border-white/5 flex gap-3">
          <select value={severityFilter} onChange={e => setSeverityFilter(e.target.value)} className="px-3 py-2 bg-white/5 border border-white/10 rounded-lg text-gray-400 text-xs"><option value="">All Severities</option><option value="critical">Critical</option><option value="warning">Warning</option><option value="info">Info</option></select>
          <select value={statusFilter} onChange={e => setStatusFilter(e.target.value)} className="px-3 py-2 bg-white/5 border border-white/10 rounded-lg text-gray-400 text-xs"><option value="">All Status</option><option value="active">Active</option><option value="acknowledged">Acknowledged</option><option value="resolved">Resolved</option></select>
        </div>

        {isLoading && <div className="flex items-center justify-center py-16 text-gray-500"><Loader2 size={24} className="animate-spin mr-2" />Loading alerts...</div>}
        {error && <div className="flex items-center justify-center py-16 text-red-400 gap-2"><AlertTriangle size={18} />{String(error)}</div>}
        {!isLoading && !error && alerts.length === 0 && (
          <div className="flex flex-col items-center justify-center py-16 text-gray-500"><BellRing size={40} className="mb-3 opacity-30" /><p className="text-sm">No alerts found</p></div>
        )}

        {!isLoading && !error && alerts.length > 0 && (
          <div className="divide-y divide-white/5">
            {alerts.map((a: Alert) => {
              const sevColors: Record<string, string> = { critical: 'bg-red-500', warning: 'bg-yellow-500', info: 'bg-blue-500' }
              const stColors: Record<string, string> = { active: 'text-red-400', acknowledged: 'text-yellow-400', resolved: 'text-gray-400' }
              const stat = a.acknowledged ? (a.status === 'resolved' ? 'resolved' : 'acknowledged') : 'active'
              return (
                <div key={a.id} className="flex items-center gap-4 p-4 hover:bg-white/[0.01] cursor-pointer">
                  <div className={`w-2 h-2 rounded-full ${sevColors[a.severity] || 'bg-gray-400'}`} />
                  <div className="flex-1 min-w-0">
                    <div className="font-medium text-sm text-white truncate">{a.message || a.alert_type || 'Alert'}</div>
                    <div className="text-xs text-gray-500">{a.source || '-'} &bull; {a.created_at ? new Date(a.created_at).toLocaleString() : '-'}</div>
                  </div>
                  <span className={`text-xs font-medium ${stColors[stat] || 'text-gray-400'}`}>{stat}</span>
                </div>
              )
            })}
          </div>
        )}
      </div>
    </div>
  )
}
