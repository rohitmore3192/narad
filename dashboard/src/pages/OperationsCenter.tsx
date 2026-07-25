import { useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import {
  Activity, Server, Box, Network, Shield, GitFork,
  Zap, TrendingUp, Clock, Layers,
  BrainCircuit, Wrench, ChevronRight
} from 'lucide-react'
import { listServers } from '../api/servers'
import { getSystemHealth } from '../api/monitoring'
import { listPm2Processes } from '../api/pm2'

function StatCard({ icon: Icon, label, value, color, sub }: {
  icon: any; label: string; value: number | string; color: string; sub?: string
}) {
  return (
    <div className="glass rounded-xl border border-white/5 p-5 hover:border-white/10 transition-all">
      <Icon size={20} className={color + ' mb-2'} />
      <div className="text-2xl font-bold text-white">{value}</div>
      <div className="text-xs text-gray-500 mt-1">{label}</div>
      {sub && <div className="text-[10px] text-gray-600 mt-0.5">{sub}</div>}
    </div>
  )
}

export function OperationsCenter() {
  const [activeTab, setActiveTab] = useState<'overview' | 'servers' | 'pm2' | 'traffic' | 'ai'>('overview')

  const { data: serverData } = useQuery({
    queryKey: ['servers'],
    queryFn: () => listServers({ limit: 100 }),
    refetchInterval: 15000,
  })

  const { data: healthData } = useQuery({
    queryKey: ['system-health'],
    queryFn: getSystemHealth,
    refetchInterval: 10000,
  })

  const { data: pm2Data } = useQuery({
    queryKey: ['pm2-processes'],
    queryFn: () => listPm2Processes({ limit: 200 }),
    refetchInterval: 10000,
  })

  const servers = serverData?.data || []
  const onlineServers = servers.filter((s: any) => s.status === 'online').length
  const degradedServers = servers.filter((s: any) => s.status === 'degraded').length
  const health: any = healthData || {}
  const pm2Processes = pm2Data?.data || []
  const pm2Online = pm2Processes.filter((p: any) => p.status === 'online').length

  const tabs = [
    { id: 'overview' as const, label: 'Overview', icon: Layers },
    { id: 'servers' as const, label: 'Servers', icon: Server },
    { id: 'pm2' as const, label: 'PM2', icon: Box },
    { id: 'traffic' as const, label: 'Traffic', icon: Network },
    { id: 'ai' as const, label: 'AI', icon: BrainCircuit },
  ]

  return (
    <div className="p-6 space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold text-white flex items-center gap-3">
            <Activity size={28} className="text-blue-400" />
            Operations Center
          </h1>
          <p className="text-gray-400 mt-1">Unified infrastructure command</p>
        </div>
        <div className="flex items-center gap-2 text-xs text-gray-500">
          <Clock size={12} /> Auto-refresh: 10s
        </div>
      </div>

      {/* Tab bar */}
      <div className="flex gap-1 p-1 glass rounded-xl border border-white/5 w-fit">
        {tabs.map(t => (
          <button key={t.id}
            onClick={() => setActiveTab(t.id)}
            className={`flex items-center gap-2 px-4 py-2 rounded-lg text-sm transition-all ${
              activeTab === t.id
                ? 'bg-blue-600 text-white'
                : 'text-gray-400 hover:text-white hover:bg-white/5'
            }`}
          >
            <t.icon size={14} />
            {t.label}
          </button>
        ))}
      </div>

      {/* Stat cards */}
      <div className="grid grid-cols-2 md:grid-cols-4 lg:grid-cols-6 gap-3">
        <StatCard icon={Server} label="Servers Online" value={onlineServers} color="text-green-400" sub={`${degradedServers} degraded`} />
        <StatCard icon={Box} label="PM2 Processes" value={pm2Online} color="text-blue-400" sub={`${pm2Processes.length} total`} />
        <StatCard icon={Activity} label="Health Score" value={health?.score || health?.health_score || '—'} color="text-purple-400" />
        <StatCard icon={Shield} label="Active Alerts" value={health?.active_alerts || 0} color="text-red-400" />
        <StatCard icon={Network} label="Connections" value={health?.active_connections || 0} color="text-cyan-400" />
        <StatCard icon={GitFork} label="Tunnels" value={health?.active_tunnels || 0} color="text-yellow-400" />
      </div>

      {/* Content area by tab */}
      {activeTab === 'overview' && (
        <div className="grid lg:grid-cols-2 gap-6">
          {/* Server list */}
          <div className="glass rounded-xl border border-white/5 p-4">
            <div className="flex items-center gap-2 mb-4">
              <Server size={16} className="text-blue-400" />
              <h3 className="text-sm font-medium text-white">Servers</h3>
              <span className="text-xs text-gray-500 ml-auto">{servers.length} total</span>
            </div>
            <div className="space-y-2 max-h-80 overflow-y-auto">
              {servers.slice(0, 10).map((s: any) => (
                <div key={s.id || s.name} className="flex items-center justify-between py-2 border-b border-white/5 last:border-0">
                  <div className="flex items-center gap-2">
                    <div className={`w-2 h-2 rounded-full ${s.status === 'online' ? 'bg-green-500' : s.status === 'degraded' ? 'bg-yellow-500' : 'bg-red-500'}`} />
                    <span className="text-sm text-gray-200">{s.name}</span>
                  </div>
                  <div className="flex items-center gap-3 text-xs text-gray-500">
                    <span>{s.os || '—'}</span>
                    <span>{s.cpu_cores || '—'} cores</span>
                    <span>{s.ram_gb || '—'} GB RAM</span>
                  </div>
                </div>
              ))}
              {servers.length === 0 && <p className="text-gray-500 text-sm text-center py-8">No servers registered</p>}
            </div>
          </div>

          {/* PM2 overview */}
          <div className="glass rounded-xl border border-white/5 p-4">
            <div className="flex items-center gap-2 mb-4">
              <Box size={16} className="text-blue-400" />
              <h3 className="text-sm font-medium text-white">PM2 Processes</h3>
              <span className="text-xs text-gray-500 ml-auto">{pm2Processes.length} total</span>
            </div>
            <div className="space-y-2 max-h-80 overflow-y-auto">
              {pm2Processes.slice(0, 10).map((p: any) => (
                <div key={p.id} className="flex items-center justify-between py-2 border-b border-white/5 last:border-0">
                  <div className="flex items-center gap-2">
                    <div className={`w-2 h-2 rounded-full ${p.status === 'online' ? 'bg-green-500' : p.status === 'errored' ? 'bg-red-500' : 'bg-gray-500'}`} />
                    <span className="text-sm text-gray-200">{p.name}</span>
                  </div>
                  <div className="flex items-center gap-3 text-xs text-gray-500">
                    <span className="font-mono">{p.cpu_percent?.toFixed(1)}% CPU</span>
                    <span className="font-mono">{p.memory_mb?.toFixed(0)} MB</span>
                    <span>{p.exec_mode}</span>
                  </div>
                </div>
              ))}
              {pm2Processes.length === 0 && <p className="text-gray-500 text-sm text-center py-8">No PM2 processes detected</p>}
            </div>
          </div>

          {/* AI Insights */}
          <div className="glass rounded-xl border border-white/5 p-4 lg:col-span-2">
            <div className="flex items-center gap-2 mb-4">
              <BrainCircuit size={16} className="text-purple-400" />
              <h3 className="text-sm font-medium text-white">AI Infrastructure Brain</h3>
            </div>
            <div className="grid grid-cols-2 md:grid-cols-4 gap-3">
              {[
                { label: 'Agents Active', value: '13', icon: BrainCircuit, color: 'text-purple-400' },
                { label: 'RCA Reports', value: '—', icon: Zap, color: 'text-yellow-400' },
                { label: 'Predictions', value: '—', icon: TrendingUp, color: 'text-green-400' },
                { label: 'Self-Heal Actions', value: '—', icon: Wrench, color: 'text-blue-400' },
              ].map(s => (
                <div key={s.label} className="bg-gray-800/50 rounded-lg p-3 text-center">
                  <s.icon size={16} className={s.color + ' mx-auto mb-1'} />
                  <div className="text-lg font-bold text-white">{s.value}</div>
                  <div className="text-[10px] text-gray-500">{s.label}</div>
                </div>
              ))}
            </div>
          </div>
        </div>
      )}

      {activeTab !== 'overview' && (
        <div className="glass rounded-xl border border-white/5 p-8 text-center">
          <p className="text-gray-400">Full {activeTab} dashboard — drill down from the sidebar navigation</p>
          <div className="flex items-center justify-center gap-1 text-xs text-gray-600 mt-2">
            <ChevronRight size={12} />
            {activeTab === 'servers' && <span>Navigate to <strong className="text-gray-400">Servers</strong> for full server management</span>}
            {activeTab === 'pm2' && <span>Navigate to <strong className="text-gray-400">PM2 Manager</strong> for full process management</span>}
            {activeTab === 'traffic' && <span>Navigate to <strong className="text-gray-400">Connections</strong> for traffic management</span>}
            {activeTab === 'ai' && <span>Navigate to <strong className="text-gray-400">AI Command</strong> for AI operations</span>}
          </div>
        </div>
      )}
    </div>
  )
}
