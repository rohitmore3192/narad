import { useState } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { motion } from 'framer-motion'
import {
  Layout, Play, CheckCircle, XCircle, Clock,
  TrendingUp, Globe, GitBranch, Layers,
  ChevronRight, Activity
} from 'lucide-react'

const BASE = 'http://localhost:9099/api/v2/blueprints'

async function fetchJSON(path: string, opts?: RequestInit) {
  const token = localStorage.getItem('narad_token')
  const headers: Record<string, string> = { 'Content-Type': 'application/json' }
  if (token) headers['Authorization'] = `Bearer ${token}`
  const res = await fetch(`${BASE}${path}`, { headers, ...opts })
  return res.json()
}

const categoryIcons: Record<string, any> = {
  trading: TrendingUp, web: Globe, microservices: GitBranch, general: Layers,
}

export function BlueprintPage() {
  const [selectedId, setSelectedId] = useState<string | null>(null)
  const queryClient = useQueryClient()

  const { data: templatesData } = useQuery({
    queryKey: ['blueprint-templates'],
    queryFn: () => fetchJSON('/templates'),
    refetchInterval: 30000,
  })

  const { data: instancesData } = useQuery({
    queryKey: ['blueprint-instances'],
    queryFn: () => fetchJSON('/instances'),
    refetchInterval: 5000,
  })

  const { data: progressData } = useQuery({
    queryKey: ['blueprint-progress', selectedId],
    queryFn: () => selectedId ? fetchJSON(`/instances/${selectedId}/progress`) : null,
    enabled: !!selectedId,
    refetchInterval: selectedId ? 3000 : false,
  })

  const executeMut = useMutation({
    mutationFn: (body: { template_id: string; instance_name: string }) =>
      fetchJSON('/execute', { method: 'POST', body: JSON.stringify(body) }),
    onSuccess: (data) => {
      setSelectedId(data.data.id)
      queryClient.invalidateQueries({ queryKey: ['blueprint-instances'] })
    },
  })

  const templates = templatesData?.data || []
  const instances = instancesData?.data || []
  const progress = progressData?.data

  const handleExecute = (template: any) => {
    const name = prompt('Instance name:', `${template.name} — ${new Date().toLocaleDateString()}`)
    if (name) {
      executeMut.mutate({ template_id: template.id, instance_name: name })
    }
  }

  return (
    <div className="p-6 space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold text-white flex items-center gap-3">
            <Layout size={28} className="text-orange-400" />
            Blueprint Engine
          </h1>
          <p className="text-gray-400 mt-1">Deploy entire infrastructure templates — one click</p>
        </div>
      </div>

      <div className="grid lg:grid-cols-3 gap-6">

        {/* Template Library */}
        <div className="lg:col-span-2 space-y-4">
          <h2 className="text-sm font-medium text-gray-400 uppercase tracking-wider">Template Library</h2>
          <div className="grid sm:grid-cols-2 gap-4">
            {templates.map((t: any) => {
              const Icon = categoryIcons[t.category] || Layers
              const actions = typeof t.actions === 'string' ? JSON.parse(t.actions) : t.actions
              return (
                <motion.div key={t.id} initial={{ opacity: 0, y: 10 }} animate={{ opacity: 1, y: 0 }}
                  className="glass rounded-xl border border-white/5 p-5 hover:border-orange-500/30 transition-all">
                  <div className="flex items-start justify-between mb-3">
                    <div className="w-10 h-10 rounded-lg bg-orange-500/10 flex items-center justify-center">
                      <Icon size={20} className="text-orange-400" />
                    </div>
                    {t.is_builtin && (
                      <span className="text-[10px] px-2 py-0.5 rounded-full bg-orange-500/20 text-orange-400">Built-in</span>
                    )}
                  </div>
                  <h3 className="text-white font-medium text-sm mb-1">{t.name}</h3>
                  <p className="text-gray-500 text-xs mb-3">{t.description}</p>

                  <div className="flex items-center gap-2 flex-wrap mb-4">
                    <span className="text-[10px] px-1.5 py-0.5 rounded bg-gray-800 text-gray-500 capitalize">{t.category}</span>
                    <span className="text-[10px] px-1.5 py-0.5 rounded bg-gray-800 text-gray-500">{actions?.length || 0} steps</span>
                    <span className="text-[10px] px-1.5 py-0.5 rounded bg-gray-800 text-gray-500">v{t.version}</span>
                  </div>

                  <div className="space-y-1.5 mb-4 max-h-24 overflow-y-auto">
                    {actions?.slice(0, 6).map((a: any, i: number) => (
                      <div key={i} className="flex items-center gap-2 text-xs">
                        <ChevronRight size={10} className="text-gray-600" />
                        <span className="text-gray-400">{a.name}</span>
                      </div>
                    ))}
                    {actions?.length > 6 && (
                      <div className="text-xs text-gray-600 pl-4">+{actions.length - 6} more steps...</div>
                    )}
                  </div>

                  <button onClick={() => handleExecute(t)}
                    disabled={executeMut.isPending}
                    className="w-full py-2 bg-orange-600 hover:bg-orange-700 disabled:opacity-50 text-white rounded-lg text-sm flex items-center justify-center gap-2 transition-colors">
                    <Play size={14} />
                    Deploy Blueprint
                  </button>
                </motion.div>
              )
            })}
          </div>
        </div>

        {/* Live Progress */}
        <div className="space-y-4">
          <h2 className="text-sm font-medium text-gray-400 uppercase tracking-wider">Recent Deployments</h2>

          {!selectedId && (
            <div className="glass rounded-xl border border-white/5 p-6 text-center">
              <Activity size={32} className="text-gray-600 mx-auto mb-2" />
              <p className="text-gray-500 text-sm">Select a running deployment to view progress</p>
            </div>
          )}

          {selectedId && progress && (
            <div className="glass rounded-xl border border-white/5 p-5 space-y-4">
              <div>
                <h3 className="text-white font-medium text-sm">{progress.name}</h3>
                <div className={`text-xs mt-1 ${progress.status === 'completed' ? 'text-green-400' : progress.status === 'failed' ? 'text-red-400' : 'text-blue-400'}`}>
                  {progress.status === 'running' ? 'In Progress' : progress.status}
                </div>
              </div>

              <div>
                <div className="flex justify-between text-xs text-gray-500 mb-1">
                  <span>Progress</span>
                  <span>{progress.current_step}/{progress.total_steps} ({Math.round(progress.progress_pct)}%)</span>
                </div>
                <div className="h-2 bg-gray-800 rounded-full overflow-hidden">
                  <div className={`h-full rounded-full transition-all duration-500 ${progress.status === 'failed' ? 'bg-red-500' : 'bg-orange-500'}`}
                    style={{ width: `${Math.max(progress.progress_pct, 5)}%` }} />
                </div>
              </div>

              <div className="grid grid-cols-2 gap-2 text-center text-xs">
                <div className="bg-gray-800/50 rounded-lg p-2">
                  <CheckCircle size={14} className="text-green-400 mx-auto mb-0.5" />
                  <span className="text-green-400 font-bold">{progress.completed}</span>
                  <div className="text-gray-500">Done</div>
                </div>
                <div className="bg-gray-800/50 rounded-lg p-2">
                  <XCircle size={14} className="text-red-400 mx-auto mb-0.5" />
                  <span className="text-red-400 font-bold">{progress.failed}</span>
                  <div className="text-gray-500">Failed</div>
                </div>
              </div>

              {progress.results?.length > 0 && (
                <div className="space-y-1.5 max-h-60 overflow-y-auto">
                  {progress.results.map((r: any, i: number) => (
                    <div key={i} className="flex items-center gap-2 text-xs py-1.5 border-b border-white/5 last:border-0">
                      {r.status === 'completed' ? (
                        <CheckCircle size={12} className="text-green-400 shrink-0" />
                      ) : r.status === 'failed' ? (
                        <XCircle size={12} className="text-red-400 shrink-0" />
                      ) : (
                        <Clock size={12} className="text-yellow-400 shrink-0" />
                      )}
                      <span className={`${r.status === 'failed' ? 'text-red-400' : 'text-gray-300'}`}>{r.action_id}</span>
                      {r.duration && <span className="text-gray-600 ml-auto">{r.duration}</span>}
                    </div>
                  ))}
                </div>
              )}
            </div>
          )}

          <div className="space-y-2">
            {instances.slice(0, 8).map((inst: any) => (
              <button key={inst.id} onClick={() => setSelectedId(inst.id)}
                className={`w-full text-left p-3 rounded-lg border text-xs transition-all ${
                  selectedId === inst.id ? 'border-orange-500/50 bg-orange-500/5' : 'border-white/5 hover:border-white/10 bg-gray-900/50'
                }`}>
                <div className="flex items-center justify-between">
                  <div>
                    <span className="text-gray-200 font-medium">{inst.name}</span>
                    <span className={`ml-2 ${inst.status === 'completed' ? 'text-green-400' : inst.status === 'failed' ? 'text-red-400' : 'text-blue-400'}`}>
                      {inst.status}
                    </span>
                  </div>
                  <div className="text-gray-600">{inst.current_step}/{inst.total_steps}</div>
                </div>
              </button>
            ))}
            {instances.length === 0 && (
              <p className="text-gray-600 text-xs text-center py-4">No deployments yet</p>
            )}
          </div>
        </div>
      </div>
    </div>
  )
}
