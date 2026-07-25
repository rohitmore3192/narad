import { useState } from 'react'
import { motion } from 'framer-motion'
import { Plus, Search, AlertTriangle, Server as ServerIcon } from 'lucide-react'
import { useQuery } from '@tanstack/react-query'
import { listServers } from '../api/servers'
import { SkeletonTable } from '../components/shared/Skeleton'

export function ServerList() {
  const [search, setSearch] = useState('')
  const [envFilter, setEnvFilter] = useState('')
  const [statusFilter, setStatusFilter] = useState('')

  const { data, isLoading, error, refetch } = useQuery({
    queryKey: ['servers', envFilter, statusFilter],
    queryFn: () => listServers({ limit: 100, env: envFilter || undefined, status: statusFilter || undefined }),
  })

  const servers = (data?.data || []).filter(s =>
    !search || s.name.toLowerCase().includes(search.toLowerCase()) || s.ip_address.includes(search)
  )

  const statusColor = (s: string) => {
    switch (s?.toLowerCase()) {
      case 'online': return 'text-green-400 bg-green-400'
      case 'degraded': return 'text-yellow-400 bg-yellow-400'
      case 'offline': return 'text-red-400 bg-red-400'
      default: return 'text-gray-400 bg-gray-400'
    }
  }

  return (
    <div>
      <motion.div initial={{ opacity: 0, y: -10 }} animate={{ opacity: 1, y: 0 }} className="flex items-center justify-between mb-6">
        <div>
          <h1 className="text-2xl font-bold text-white">Servers</h1>
          <p className="text-gray-400 text-sm mt-1">{data?.meta?.total ?? '...'} servers registered</p>
        </div>
        <div className="flex gap-2">
          <button onClick={() => refetch()} className="px-3 py-2 bg-white/5 border border-white/10 rounded-lg text-gray-400 text-xs hover:bg-white/10" title="Refresh">↻</button>
          <button className="px-4 py-2 bg-blue-600 text-white rounded-lg text-sm hover:bg-blue-700 flex items-center gap-2"><Plus size={14} />Add Server</button>
        </div>
      </motion.div>

      <div className="glass-card overflow-hidden">
        <div className="p-3 border-b border-white/5 flex gap-3">
          <div className="relative flex-1"><Search size={13} className="absolute left-3 top-1/2 -translate-y-1/2 text-gray-500" /><input value={search} onChange={e => setSearch(e.target.value)} placeholder="Search servers..." className="w-full pl-8 pr-3 py-2 bg-white/5 border border-white/10 rounded-lg text-white text-xs placeholder-gray-500 focus:outline-none focus:border-blue-500" /></div>
          <select value={envFilter} onChange={e => setEnvFilter(e.target.value)} className="px-3 py-2 bg-white/5 border border-white/10 rounded-lg text-gray-400 text-xs"><option value="">All Environments</option><option value="Production">Production</option><option value="Staging">Staging</option><option value="Development">Development</option></select>
          <select value={statusFilter} onChange={e => setStatusFilter(e.target.value)} className="px-3 py-2 bg-white/5 border border-white/10 rounded-lg text-gray-400 text-xs"><option value="">All Status</option><option value="online">Online</option><option value="degraded">Degraded</option><option value="offline">Offline</option></select>
        </div>

        {isLoading && <SkeletonTable rows={6} cols={8} />}

        {error && (
          <div className="flex items-center justify-center py-16 text-red-400 gap-2"><AlertTriangle size={18} />{String(error)}</div>
        )}

        {!isLoading && !error && servers.length === 0 && (
          <div className="flex flex-col items-center justify-center py-16 text-gray-500"><ServerIcon size={40} className="mb-3 opacity-30" /><p className="text-sm">No servers found</p><p className="text-xs mt-1">Add your first server to get started</p></div>
        )}

        {!isLoading && !error && servers.length > 0 && (
          <table className="w-full text-xs"><thead><tr className="border-b border-white/5">{['Name','IP','OS','CPU','RAM','Disk','Status','Env'].map(h => <th key={h} className="text-left p-3 text-gray-500 font-medium">{h}</th>)}</tr></thead>
            <tbody>{servers.map((s, i) => (
              <motion.tr key={s.id || i} initial={{ opacity: 0 }} animate={{ opacity: 1 }} transition={{ delay: i * 0.03 }} className="border-b border-white/[0.02] hover:bg-white/[0.01] cursor-pointer">
                <td className="p-3 text-white font-medium">{s.name}</td>
                <td className="p-3 text-gray-400 font-mono text-[11px]">{s.ip_address}</td>
                <td className="p-3 text-gray-400">{s.os}</td>
                <td className="p-3 text-gray-400">{s.cpu_cores} cores</td>
                <td className="p-3 text-gray-400">{s.ram_gb} GB</td>
                <td className="p-3 text-gray-400">{s.disk_gb} GB</td>
                <td className="p-3"><span className={`inline-flex items-center gap-1.5 text-[11px] ${statusColor(s.status)}`}><span className={`w-1.5 h-1.5 rounded-full ${statusColor(s.status)}`} />{s.status || 'unknown'}</span></td>
                <td className="p-3 text-gray-500">{s.environment || '-'}</td>
              </motion.tr>
            ))}</tbody></table>
        )}
      </div>
    </div>
  )
}
