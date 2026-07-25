import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import {   Zap, Play, Square, RefreshCw, Clock, CheckCircle, AlertTriangle } from 'lucide-react'

const BASE = 'http://localhost:8080/api/v2/automation'

async function fetchJSON(path: string, opts?: RequestInit) {
  const token = localStorage.getItem('narad_token')
  const headers: Record<string, string> = { 'Content-Type': 'application/json' }
  if (token) headers['Authorization'] = `Bearer ${token}`
  const res = await fetch(`${BASE}${path}`, { headers, ...opts })
  return res.json()
}

const triggerIcons: Record<string, string> = {
  cpu_threshold: '⚡', memory_threshold: '🧠', disk_threshold: '💾',
  tunnel_down: '🔌', tunnel_degraded: '📶', ssl_expiring: '🔒',
  ssl_expired: '🔓', service_down: '🛑', pm2_crashed: '💥',
}

export function AutomationPage() {
  const queryClient = useQueryClient()

  const { data: rulesData } = useQuery({
    queryKey: ['automation-rules'],
    queryFn: () => fetchJSON('/rules'),
    refetchInterval: 15000,
  })

  const { data: eventsData } = useQuery({
    queryKey: ['automation-events'],
    queryFn: () => fetchJSON('/events'),
    refetchInterval: 10000,
  })

  const toggleMut = useMutation({
    mutationFn: (id: string) => fetchJSON(`/rules/${id}/toggle`, { method: 'POST' }),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['automation-rules'] }),
  })

  const rules = rulesData?.data || []
  const events = eventsData?.data || []

  const enabledCount = rules.filter((r: any) => r.status === 'enabled').length
  const recentEvents = events.slice(0, 30)

  return (
    <div className="p-6 space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold text-white flex items-center gap-3">
            <Zap size={28} className="text-yellow-400" /> Automation Engine
          </h1>
          <p className="text-gray-400 mt-1">Infrastructure manages itself</p>
        </div>
        <div className="flex items-center gap-3 text-xs">
          <span className="text-gray-500">{enabledCount}/{rules.length} rules active</span>
          <span className="w-2 h-2 rounded-full bg-green-500 animate-pulse" />
        </div>
      </div>

      <div className="grid lg:grid-cols-3 gap-6">
        {/* Rules */}
        <div className="lg:col-span-2 space-y-3">
          {rules.map((rule: any) => {
            const actions = typeof rule.actions === 'string' ? JSON.parse(rule.actions) : rule.actions
            return (
              <div key={rule.id} className="glass rounded-xl border border-white/5 p-4 hover:border-white/10 transition-all">
                <div className="flex items-start justify-between">
                  <div className="flex items-center gap-3">
                    <span className="text-lg">{triggerIcons[rule.trigger] || '⚙️'}</span>
                    <div>
                      <div className="flex items-center gap-2">
                        <h3 className="text-white font-medium text-sm">{rule.name}</h3>
                        {rule.is_builtin && (
                          <span className="text-[10px] px-1.5 py-0.5 rounded-full bg-yellow-500/20 text-yellow-400">Built-in</span>
                        )}
                      </div>
                      <p className="text-gray-500 text-xs mt-0.5">{rule.description}</p>
                    </div>
                  </div>
                  <button onClick={() => toggleMut.mutate(rule.id)}
                    className={`px-3 py-1.5 rounded-lg text-xs transition-all flex items-center gap-1.5 ${
                      rule.status === 'enabled' ? 'bg-green-600/20 text-green-400 hover:bg-green-600/30' : 'bg-gray-700 text-gray-500 hover:bg-gray-600'
                    }`}>
                    {rule.status === 'enabled' ? <><Square size={12} /> Enabled</> : <><Play size={12} /> Disabled</>}
                  </button>
                </div>

                <div className="mt-3 flex items-center gap-4 text-xs text-gray-500">
                  <span>Trigger: <span className="text-gray-400">{rule.trigger}</span></span>
                  <span>Cooldown: <span className="text-gray-400">{rule.cooldown_seconds}s</span></span>
                  <span>Runs: <span className="text-gray-400">{rule.run_count}</span></span>
                  {rule.last_run_at && (
                    <span>Last: <span className="text-gray-400">{new Date(rule.last_run_at).toLocaleTimeString()}</span></span>
                  )}
                </div>

                <div className="mt-2 flex gap-1.5 flex-wrap">
                  {actions?.map((a: any, i: number) => (
                    <span key={i} className="text-[10px] px-1.5 py-0.5 rounded bg-gray-800 text-gray-400">
                      {a.type} → {a.target || a.message?.slice(0, 20)}
                    </span>
                  ))}
                </div>
              </div>
            )
          })}
        </div>

        {/* Events log */}
        <div className="space-y-3">
          <h3 className="text-sm font-medium text-gray-400 uppercase tracking-wider flex items-center gap-2">
            <Clock size={14} /> Recent Events
          </h3>
          <div className="space-y-1.5 max-h-[600px] overflow-y-auto">
            {recentEvents.map((evt: any) => (
              <div key={evt.id} className="glass rounded-lg border border-white/5 p-3 text-xs">
                <div className="flex items-center justify-between mb-1">
                  <span className="font-medium text-gray-300">{evt.rule_name}</span>
                  {evt.status === 'completed' ? <CheckCircle size={12} className="text-green-400" /> :
                   evt.status === 'partial_failure' ? <AlertTriangle size={12} className="text-yellow-400" /> :
                   <RefreshCw size={12} className="text-blue-400 animate-spin" />}
                </div>
                <div className="text-gray-500">
                  {evt.entity_type}:{evt.entity_id?.slice(0, 12)} · {evt.trigger}
                </div>
                <div className="text-gray-600 mt-0.5">{new Date(evt.created_at).toLocaleString()}</div>
              </div>
            ))}
            {recentEvents.length === 0 && (
              <p className="text-gray-600 text-xs text-center py-6">No automation events yet</p>
            )}
          </div>
        </div>
      </div>
    </div>
  )
}
