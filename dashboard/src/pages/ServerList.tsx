import { useState } from 'react'
import { motion } from 'framer-motion'
import { Plus, Search, AlertTriangle, Server as ServerIcon, RefreshCw } from 'lucide-react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { listServers, createServer, deleteServer } from '../api/servers'
import { SkeletonTable } from '../components/shared/Skeleton'

const statusBadge: Record<string, string> = {
  online: 'bg-green-500/20 text-green-400 border-green-500/30',
  offline: 'bg-red-500/20 text-red-400 border-red-500/30',
  degraded: 'bg-yellow-500/20 text-yellow-400 border-yellow-500/30',
  maintenance: 'bg-blue-500/20 text-blue-400 border-blue-500/30',
}

export function ServerList() {
  const [search, setSearch] = useState('')
  const [envFilter, setEnvFilter] = useState('')
  const [statusFilter, setStatusFilter] = useState('')
  const [showForm, setShowForm] = useState(false)
  const [form, setForm] = useState({ name: '', os: '', cpu: 4, ram: 16, disk: 100, env: 'development' })
  const queryClient = useQueryClient()

  const { data, isLoading, error, refetch } = useQuery({
    queryKey: ['servers', envFilter, statusFilter],
    queryFn: () => listServers({ limit: 100, env: envFilter || undefined, status: statusFilter || undefined }),
  })

  const addMut = useMutation({
    mutationFn: () => createServer({ name: form.name, os: form.os, cpu_cores: form.cpu, ram_gb: form.ram, disk_gb: form.disk, environment: form.env, ip_address: '', status: 'offline' }),
    onSuccess: () => { queryClient.invalidateQueries({ queryKey: ['servers'] }); setShowForm(false); setForm({ name: '', os: '', cpu: 4, ram: 16, disk: 100, env: 'development' }) },
  })

  const delMut = useMutation({
    mutationFn: (id: string) => deleteServer(id),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['servers'] }),
  })

  const servers = data?.data || []
  const filtered = servers.filter((s: any) =>
    !search || s.name?.toLowerCase().includes(search.toLowerCase()) || (s.ip_address || '').includes(search)
  )

  return (
    <div className="p-6 space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold text-white flex items-center gap-2"><ServerIcon size={24} className="text-blue-400" />Servers</h1>
          <p className="text-gray-400 text-sm mt-1">{servers.length} servers registered</p>
        </div>
        <div className="flex gap-2">
          <button onClick={() => setShowForm(true)} className="px-4 py-2 bg-blue-600 hover:bg-blue-700 text-white rounded-lg text-sm flex items-center gap-2 transition-colors">
            <Plus size={14} />Add Server
          </button>
          <button onClick={() => refetch()} className="px-4 py-2 bg-gray-700 hover:bg-gray-600 text-gray-200 rounded-lg text-sm flex items-center gap-2 transition-colors">
            <RefreshCw size={14} />
          </button>
        </div>
      </div>

      {showForm && (
        <div className="glass rounded-xl border border-white/5 p-6">
          <h3 className="text-white font-medium mb-4">Add Server</h3>
          <div className="grid grid-cols-2 gap-4">
            <input value={form.name} onChange={e => setForm({ ...form, name: e.target.value })} placeholder="Server name" className="bg-gray-800 border border-gray-700 rounded-lg px-3 py-2 text-gray-200 text-sm" />
            <input value={form.os} onChange={e => setForm({ ...form, os: e.target.value })} placeholder="OS (e.g. Ubuntu 24.04)" className="bg-gray-800 border border-gray-700 rounded-lg px-3 py-2 text-gray-200 text-sm" />
            <input type="number" value={form.cpu} onChange={e => setForm({ ...form, cpu: +e.target.value })} placeholder="CPU cores" className="bg-gray-800 border border-gray-700 rounded-lg px-3 py-2 text-gray-200 text-sm" />
            <input type="number" value={form.ram} onChange={e => setForm({ ...form, ram: +e.target.value })} placeholder="RAM GB" className="bg-gray-800 border border-gray-700 rounded-lg px-3 py-2 text-gray-200 text-sm" />
            <input type="number" value={form.disk} onChange={e => setForm({ ...form, disk: +e.target.value })} placeholder="Disk GB" className="bg-gray-800 border border-gray-700 rounded-lg px-3 py-2 text-gray-200 text-sm" />
            <select value={form.env} onChange={e => setForm({ ...form, env: e.target.value })} className="bg-gray-800 border border-gray-700 rounded-lg px-3 py-2 text-gray-200 text-sm">
              <option value="development">Development</option><option value="staging">Staging</option><option value="production">Production</option>
            </select>
          </div>
          <div className="flex gap-2 mt-4">
            <button onClick={() => addMut.mutate()} disabled={!form.name || addMut.isPending} className="px-4 py-2 bg-blue-600 hover:bg-blue-700 disabled:opacity-50 text-white rounded-lg text-sm">Add</button>
            <button onClick={() => setShowForm(false)} className="px-4 py-2 bg-gray-700 hover:bg-gray-600 text-gray-300 rounded-lg text-sm">Cancel</button>
          </div>
        </div>
      )}

      <div className="flex gap-3">
        <div className="relative flex-1"><Search size={16} className="absolute left-3 top-1/2 -translate-y-1/2 text-gray-500" /><input placeholder="Search..." value={search} onChange={e => setSearch(e.target.value)} className="w-full pl-10 pr-4 py-2.5 bg-gray-800 border border-gray-700 rounded-lg text-gray-200 text-sm focus:outline-none focus:border-blue-500" /></div>
        <select value={envFilter} onChange={e => setEnvFilter(e.target.value)} className="px-4 py-2.5 bg-gray-800 border border-gray-700 rounded-lg text-gray-200 text-sm"><option value="">All Environments</option><option value="production">Production</option><option value="staging">Staging</option><option value="development">Development</option></select>
        <select value={statusFilter} onChange={e => setStatusFilter(e.target.value)} className="px-4 py-2.5 bg-gray-800 border border-gray-700 rounded-lg text-gray-200 text-sm"><option value="">All Status</option><option value="online">Online</option><option value="offline">Offline</option><option value="degraded">Degraded</option></select>
      </div>

      {isLoading ? <SkeletonTable rows={5} /> :
       error ? <div className="text-center py-10 glass rounded-xl border border-red-500/20"><AlertTriangle size={32} className="text-red-400 mx-auto mb-3" /><p className="text-red-400 text-sm">Failed to load servers</p></div> :
       filtered.length === 0 ? <div className="text-center py-16 glass rounded-xl border border-white/5"><ServerIcon size={48} className="text-gray-600 mx-auto mb-3" /><p className="text-gray-400">No servers yet</p><p className="text-gray-600 text-sm mt-2">Click Add Server or install the Agent</p></div> :
       <div className="glass rounded-xl border border-white/5 overflow-hidden"><table className="w-full text-sm"><thead><tr className="border-b border-white/5 text-left text-gray-400 text-xs uppercase tracking-wider">            <th className="py-3 px-4">Server</th><th className="py-3 px-4">IP</th><th className="py-3 px-4">OS</th><th className="py-3 px-4">CPU</th><th className="py-3 px-4">RAM</th><th className="py-3 px-4">Status</th><th className="py-3 px-4 w-10"></th></tr></thead><tbody>{filtered.map((s: any) => (<motion.tr key={s.id || s.name} initial={{ opacity: 0 }} animate={{ opacity: 1 }} className="border-b border-white/5 hover:bg-white/5 cursor-pointer"><td className="py-3 px-4 text-gray-200 font-medium">{s.name}</td>                <td className="py-3 px-4 text-gray-400 font-mono text-xs">{s.ip_address || '—'}</td><td className="py-3 px-4 text-gray-400">{s.os || '—'}</td><td className="py-3 px-4 text-gray-400">{s.cpu_cores ? `${s.cpu_cores} cores` : '—'}</td><td className="py-3 px-4 text-gray-400">{s.ram_gb ? `${s.ram_gb} GB` : '—'}</td><td className="py-3 px-4"><span className={`text-xs px-2 py-1 rounded-full border ${statusBadge[s.status] || 'bg-gray-500/20 text-gray-400 border-gray-500/30'}`}>{s.status || 'unknown'}</span></td><td className="py-3 px-4"><button onClick={(e: any) => { e.stopPropagation(); if (confirm('Delete server?')) delMut.mutate(s.id) }} className="text-red-400 hover:text-red-300 text-xs" title="Delete">✕</button></td></motion.tr>))}</tbody></table></div>}
    </div>
  )
}
