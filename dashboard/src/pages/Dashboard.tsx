import { motion } from 'framer-motion'
import { Server, Activity, Link2, AlertTriangle, TrendingUp, Loader2 } from 'lucide-react'
import { useQuery } from '@tanstack/react-query'
import { listServers } from '../api/servers'
import { getDashboardSummary, getSystemHealth } from '../api/monitoring'
import { SkeletonCard, SkeletonTable } from '../components/shared/Skeleton'

type HealthData = Record<string, any>

export function Dashboard() {
  const { data: serverData, isLoading: sLoading } = useQuery({ queryKey: ['servers'], queryFn: () => listServers({ limit: 100 }) })
  const { data: health, isLoading: hLoading } = useQuery({ queryKey: ['health'], queryFn: getSystemHealth })
  const { data: summary, isLoading: smLoading } = useQuery({ queryKey: ['dashboard-summary'], queryFn: getDashboardSummary })

  const servers = serverData?.data || []
  const online = servers.filter((s: any) => s.status === 'online').length
  const total = serverData?.meta?.total || servers.length
  const isLoading = sLoading || hLoading || smLoading

  const metrics: HealthData = health || summary || {}
  const healthScore = metrics?.health_score || metrics?.score || (total > 0 ? Math.round(online/total*100) : 0)
  const activeConns = metrics?.active_connections || metrics?.connections || 0
  const activeAlerts = metrics?.active_alerts || metrics?.alerts || 0

  return (
    <div>
      <motion.div initial={{ opacity: 0, y: -10 }} animate={{ opacity: 1, y: 0 }} className="mb-6">
        <h1 className="text-2xl font-bold text-white">Dashboard</h1>
        <p className="text-gray-400 text-sm mt-1">
          {isLoading ? 'Loading...' : `${online}/${total} servers online · Health: ${healthScore}/100`}
        </p>
      </motion.div>

      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4 mb-6">
        {isLoading ? Array.from({ length: 4 }).map((_, i) => <SkeletonCard key={i} />) : [
          { icon: Server, label: 'Servers Online', value: `${online}/${total}`, color: '#22C55E' },
          { icon: Activity, label: 'Health Score', value: `${healthScore}/100`, color: '#3B82F6' },
          { icon: Link2, label: 'Active Connections', value: activeConns, color: '#8B5CF6' },
          { icon: AlertTriangle, label: 'Active Alerts', value: activeAlerts, color: activeAlerts > 0 ? '#EF4444' : '#22C55E' },
        ].map(m => (
          <motion.div key={m.label} initial={{ opacity: 0, y: 10 }} animate={{ opacity: 1, y: 0 }} className="glass-card p-4">
            <div className="flex items-center gap-2 mb-3">
              <m.icon size={14} style={{ color: m.color }} />
              <span className="text-gray-500 text-[10px] uppercase tracking-wider">{m.label}</span>
            </div>
            <div className="text-2xl font-bold" style={{ color: m.color }}>{m.value}</div>
          </motion.div>
        ))}
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6 mb-6">
        <div className="glass-card p-5">
          <h2 className="text-white font-semibold text-sm mb-4 flex items-center gap-2"><Server size={16} className="text-blue-400" />Server Health</h2>
          {isLoading ? <SkeletonTable rows={3} cols={5} /> : servers.length === 0 ? (
            <div className="text-center py-8 text-gray-500 text-sm">No servers registered</div>
          ) : (
            <table className="w-full text-xs"><thead><tr className="border-b border-white/5">{['Server','IP','Status','CPU','RAM'].map(h => <th key={h} className="text-left p-2 text-gray-500 font-medium">{h}</th>)}</tr></thead>
              <tbody>{servers.slice(0, 10).map((s: any) => {
                const sc = s.status === 'online' ? '#22C55E' : s.status === 'degraded' ? '#F59E0B' : '#EF4444'
                return (
                  <tr key={s.id} className="border-b border-white/[0.02] hover:bg-white/[0.01]">
                    <td className="p-2 text-white">{s.name}</td>
                    <td className="p-2 text-gray-400 font-mono text-[11px]">{s.ip_address || '-'}</td>
                    <td className="p-2"><span className="inline-flex items-center gap-1.5" style={{ color: sc }}><span className="w-1.5 h-1.5 rounded-full" style={{ background: sc }} />{s.status || 'unknown'}</span></td>
                    <td className="p-2 text-gray-400">{s.cpu_cores} cores</td>
                    <td className="p-2 text-gray-400">{s.ram_gb} GB</td>
                  </tr>
                )
              })}</tbody></table>
          )}
        </div>

        <div className="glass-card p-5">
          <h2 className="text-white font-semibold text-sm mb-4 flex items-center gap-2"><TrendingUp size={16} className="text-purple-400" />Live Activity</h2>
          <div className="space-y-3">
            {isLoading ? <div className="flex items-center justify-center py-8"><Loader2 size={20} className="animate-spin text-gray-500" /></div> : (
              <div className="text-left space-y-2">
                <div className="text-xs text-green-400 bg-green-400/5 p-2 rounded">Servers: {online} online of {total} total</div>
                <div className="text-xs text-blue-400 bg-blue-400/5 p-2 rounded">Health Score: {healthScore}/100</div>
                {activeConns > 0 && <div className="text-xs text-purple-400 bg-purple-400/5 p-2 rounded">Active Connections: {activeConns}</div>}
                {activeAlerts > 0 && <div className="text-xs text-red-400 bg-red-400/5 p-2 rounded">Active Alerts: {activeAlerts}</div>}
                <div className="text-xs text-gray-500 bg-white/5 p-2 rounded">Dashboard shows live API data from NCC</div>
              </div>
            )}
          </div>
        </div>
      </div>
    </div>
  )
}
