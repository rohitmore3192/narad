import { useState } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { motion, AnimatePresence } from 'framer-motion'
import {
  Box, Play, Square, RotateCw, Trash2, Maximize2,
  Search, Server, AlertTriangle,
  Terminal, RefreshCw, Activity, Layers
} from 'lucide-react'
import {
  listPm2Processes, startPm2Process, stopPm2Process,
  restartPm2Process, deletePm2Process, scalePm2Process,
  getPm2Logs, getPm2Summary
} from '../api/pm2'

const statusColors: Record<string, string> = {
  online: 'bg-green-100 text-green-700 border-green-200',
  stopping: 'bg-yellow-100 text-yellow-700 border-yellow-200',
  stopped: 'bg-gray-100 text-gray-600 border-gray-200',
  launching: 'bg-blue-100 text-blue-700 border-blue-200',
  errored: 'bg-red-100 text-red-700 border-red-200',
  unknown: 'bg-gray-100 text-gray-500 border-gray-200',
}

const statusDots: Record<string, string> = {
  online: 'bg-green-500',
  stopping: 'bg-yellow-500',
  stopped: 'bg-gray-400',
  launching: 'bg-blue-500',
  errored: 'bg-red-500',
  unknown: 'bg-gray-300',
}

function formatUptime(seconds: number): string {
  if (seconds < 60) return `${seconds}s`
  if (seconds < 3600) return `${Math.floor(seconds / 60)}m`
  if (seconds < 86400) return `${Math.floor(seconds / 3600)}h ${Math.floor((seconds % 3600) / 60)}m`
  return `${Math.floor(seconds / 86400)}d ${Math.floor((seconds % 86400) / 3600)}h`
}

export function Pm2Page() {
  const [search, setSearch] = useState('')
  const [statusFilter, setStatusFilter] = useState('')
  const [selectedProcess, setSelectedProcess] = useState<number | null>(null)
  const queryClient = useQueryClient()

  const { data: processesData, isLoading } = useQuery({
    queryKey: ['pm2-processes', search, statusFilter],
    queryFn: () => listPm2Processes({ search: search || undefined, status: statusFilter || undefined, limit: 200 }),
    refetchInterval: 10000,
  })

  const { data: summaryData } = useQuery({
    queryKey: ['pm2-summary'],
    queryFn: getPm2Summary,
    refetchInterval: 15000,
  })

  const { data: logsData } = useQuery({
    queryKey: ['pm2-logs', selectedProcess],
    queryFn: () => selectedProcess ? getPm2Logs(selectedProcess, 100) : null,
    enabled: !!selectedProcess,
    refetchInterval: 5000,
  })

  const restartMut = useMutation({ mutationFn: restartPm2Process, onSuccess: () => queryClient.invalidateQueries({ queryKey: ['pm2-processes'] }) })
  const stopMut = useMutation({ mutationFn: stopPm2Process, onSuccess: () => queryClient.invalidateQueries({ queryKey: ['pm2-processes'] }) })
  const startMut = useMutation({ mutationFn: startPm2Process, onSuccess: () => queryClient.invalidateQueries({ queryKey: ['pm2-processes'] }) })
  const deleteMut = useMutation({ mutationFn: deletePm2Process, onSuccess: () => queryClient.invalidateQueries({ queryKey: ['pm2-processes'] }) })
  const scaleMut = useMutation({ mutationFn: ({ id, n }: { id: number; n: number }) => scalePm2Process(id, n), onSuccess: () => queryClient.invalidateQueries({ queryKey: ['pm2-processes'] }) })

  const processes = processesData?.data || []
  const summary = summaryData?.data
  const logs = logsData?.data || []

  return (
    <div className="p-6 space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold text-white flex items-center gap-3">
            <Box size={28} className="text-blue-400" />
            PM2 Manager
          </h1>
          <p className="text-gray-400 mt-1">Manage PM2 processes across all servers</p>
        </div>
        <button onClick={() => queryClient.invalidateQueries({ queryKey: ['pm2-processes'] })}
          className="px-4 py-2 bg-gray-700 hover:bg-gray-600 text-gray-200 rounded-lg text-sm flex items-center gap-2 transition-colors">
          <RefreshCw size={14} /> Refresh
        </button>
      </div>

      <div className="grid grid-cols-2 md:grid-cols-5 gap-3">
        {[
          { label: 'Total', value: summary?.total || 0, icon: Layers, color: 'text-blue-400' },
          { label: 'Online', value: summary?.online || 0, icon: Activity, color: 'text-green-400' },
          { label: 'Stopped', value: summary?.stopped || 0, icon: Square, color: 'text-gray-400' },
          { label: 'Errored', value: summary?.errored || 0, icon: AlertTriangle, color: 'text-red-400' },
          { label: 'Servers', value: summary ? Object.keys(summary).length - 1 : 0, icon: Server, color: 'text-purple-400' },
        ].map(s => (
          <div key={s.label} className="glass rounded-xl p-4 border border-white/5">
            <s.icon size={18} className={s.color + ' mb-2'} />
            <div className="text-2xl font-bold text-white">{s.value}</div>
            <div className="text-xs text-gray-500">{s.label}</div>
          </div>
        ))}
      </div>

      <div className="flex gap-3">
        <div className="relative flex-1">
          <Search size={16} className="absolute left-3 top-1/2 -translate-y-1/2 text-gray-500" />
          <input
            type="text" placeholder="Search processes..." value={search}
            onChange={e => setSearch(e.target.value)}
            className="w-full pl-10 pr-4 py-2.5 bg-gray-800 border border-gray-700 rounded-lg text-gray-200 text-sm focus:outline-none focus:border-blue-500"
          />
        </div>
        <select value={statusFilter} onChange={e => setStatusFilter(e.target.value)}
          className="px-4 py-2.5 bg-gray-800 border border-gray-700 rounded-lg text-gray-200 text-sm focus:outline-none">
          <option value="">All Status</option>
          <option value="online">Online</option>
          <option value="stopped">Stopped</option>
          <option value="errored">Errored</option>
        </select>
      </div>

      <div className="grid lg:grid-cols-3 gap-6">
        <div className="lg:col-span-2 space-y-3">
          {isLoading ? (
            <div className="text-gray-400 text-center py-12">Loading PM2 processes...</div>
          ) : processes.length === 0 ? (
            <div className="text-center py-12 glass rounded-xl border border-white/5">
              <Box size={48} className="text-gray-600 mx-auto mb-3" />
              <p className="text-gray-400">No PM2 processes found</p>
              <p className="text-gray-600 text-sm mt-1">Deploy the Narad Agent on servers with PM2 to auto-discover processes</p>
            </div>
          ) : (
            <AnimatePresence>
              {processes.map(p => (
                <motion.div key={p.id} initial={{ opacity: 0, y: 10 }} animate={{ opacity: 1, y: 0 }}
                  onClick={() => setSelectedProcess(selectedProcess === p.id ? null : p.id)}
                  className={`glass rounded-xl border p-4 cursor-pointer transition-all ${
                    selectedProcess === p.id ? 'border-blue-500/50 bg-blue-500/5' : 'border-white/5 hover:border-white/10'
                  }`}>
                  <div className="flex items-center justify-between">
                    <div className="flex items-center gap-3">
                      <div className={`w-2.5 h-2.5 rounded-full ${statusDots[p.status] || 'bg-gray-500'} animate-pulse`} />
                      <div>
                        <div className="text-white font-medium text-sm">{p.name}</div>
                        <div className="text-gray-500 text-xs">{p.script_path || p.exec_interpreter} · {p.exec_mode}</div>
                      </div>
                    </div>
                    <div className="flex items-center gap-2">
                      <span className={`text-xs px-2 py-0.5 rounded-full border ${statusColors[p.status] || ''}`}>
                        {p.status}
                      </span>
                    </div>
                  </div>

                  <div className="grid grid-cols-4 gap-4 mt-3 pt-3 border-t border-white/5">
                    <div className="text-center">
                      <div className="text-xs text-gray-500">CPU</div>
                      <div className="text-sm font-mono text-white">{p.cpu_percent.toFixed(1)}%</div>
                    </div>
                    <div className="text-center">
                      <div className="text-xs text-gray-500">Memory</div>
                      <div className="text-sm font-mono text-white">{p.memory_mb.toFixed(0)} MB</div>
                    </div>
                    <div className="text-center">
                      <div className="text-xs text-gray-500">Uptime</div>
                      <div className="text-sm font-mono text-white">{formatUptime(p.uptime_seconds)}</div>
                    </div>
                    <div className="text-center">
                      <div className="text-xs text-gray-500">Restarts</div>
                      <div className="text-sm font-mono text-white">{p.restarts}</div>
                    </div>
                  </div>

                  {selectedProcess === p.id && (
                    <motion.div initial={{ opacity: 0, height: 0 }} animate={{ opacity: 1, height: 'auto' }} className="mt-3 pt-3 border-t border-white/5">
                      <div className="flex gap-2 flex-wrap">
                        {p.status !== 'online' && (
                          <button onClick={(e) => { e.stopPropagation(); startMut.mutate(p.id) }}
                            className="px-3 py-1.5 bg-green-600 hover:bg-green-700 text-white rounded text-xs flex items-center gap-1">
                            <Play size={12} /> Start
                          </button>
                        )}
                        {p.status === 'online' && (
                          <button onClick={(e) => { e.stopPropagation(); stopMut.mutate(p.id) }}
                            className="px-3 py-1.5 bg-yellow-600 hover:bg-yellow-700 text-white rounded text-xs flex items-center gap-1">
                            <Square size={12} /> Stop
                          </button>
                        )}
                        <button onClick={(e) => { e.stopPropagation(); restartMut.mutate(p.id) }}
                          className="px-3 py-1.5 bg-blue-600 hover:bg-blue-700 text-white rounded text-xs flex items-center gap-1">
                          <RotateCw size={12} /> Restart
                        </button>
                        {p.exec_mode === 'cluster' && (
                          <button onClick={(e) => { e.stopPropagation(); const n = prompt('Instances:', String(p.instances)); if (n) scaleMut.mutate({ id: p.id, n: parseInt(n) }) }}
                            className="px-3 py-1.5 bg-purple-600 hover:bg-purple-700 text-white rounded text-xs flex items-center gap-1">
                            <Maximize2 size={12} /> Scale ({p.instances})
                          </button>
                        )}
                        <button onClick={(e) => { e.stopPropagation(); if (confirm(`Delete ${p.name}?`)) deleteMut.mutate(p.id) }}
                          className="px-3 py-1.5 bg-red-600/20 hover:bg-red-600/40 text-red-400 rounded text-xs flex items-center gap-1 border border-red-600/30">
                          <Trash2 size={12} /> Delete
                        </button>
                      </div>
                    </motion.div>
                  )}
                </motion.div>
              ))}
            </AnimatePresence>
          )}
        </div>

        <div className="glass rounded-xl border border-white/5 p-4 h-fit sticky top-6">
          <div className="flex items-center gap-2 mb-3">
            <Terminal size={16} className="text-gray-400" />
            <h3 className="text-sm font-medium text-white">Logs</h3>
            {selectedProcess && (
              <span className="text-xs text-gray-500">
                — {processes.find(p => p.id === selectedProcess)?.name}
              </span>
            )}
          </div>

          {!selectedProcess ? (
            <p className="text-gray-500 text-sm text-center py-8">Select a process to view logs</p>
          ) : logs.length === 0 ? (
            <p className="text-gray-500 text-sm text-center py-8">No logs available</p>
          ) : (
            <div className="bg-gray-950 rounded-lg p-3 max-h-96 overflow-y-auto font-mono text-xs">
              {logs.map((log, i) => (
                <div key={i} className="py-0.5 border-b border-gray-800/50 last:border-0">
                  <span className={log.stream === 'err' ? 'text-red-400' : 'text-gray-300'}>
                    {log.message}
                  </span>
                </div>
              ))}
            </div>
          )}
        </div>
      </div>
    </div>
  )
}
