import { useState } from 'react'
import { motion } from 'framer-motion'
import { Plus, Search, AlertTriangle, Link2 } from 'lucide-react'
import { useQuery } from '@tanstack/react-query'
import { listConnections } from '../api/connections'
import { SkeletonTable } from '../components/shared/Skeleton'

export function ConnectionManager() {
  const [search, setSearch] = useState('')
  const [protoFilter, setProtoFilter] = useState('')
  const [statusFilter, setStatusFilter] = useState('')

  const { data, isLoading, error, refetch } = useQuery({
    queryKey: ['connections'],
    queryFn: () => listConnections({ limit: 100 }),
  })

  const connections = (data?.data || []).filter(c =>
    !search || c.source_id?.toLowerCase().includes(search.toLowerCase()) || c.destination_id?.toLowerCase().includes(search.toLowerCase()) ||
    c.protocol?.toLowerCase().includes(search.toLowerCase())
  ).filter(c => !protoFilter || c.protocol === protoFilter)
   .filter(c => !statusFilter || c.status === statusFilter)

  const protocols = [...new Set((data?.data || []).map(c => c.protocol).filter(Boolean))]

  const statusColor = (s: string) => {
    switch (s?.toLowerCase()) {
      case 'connected': return 'text-green-400 bg-green-400'
      case 'degraded': return 'text-yellow-400 bg-yellow-400'
      case 'disconnected': return 'text-red-400 bg-red-400'
      default: return 'text-gray-400 bg-gray-400'
    }
  }

  return (
    <div>
      <motion.div initial={{ opacity: 0, y: -10 }} animate={{ opacity: 1, y: 0 }} className="flex items-center justify-between mb-6">
        <div><h1 className="text-2xl font-bold text-white">Connections</h1><p className="text-gray-400 text-sm mt-1">{data?.data?.length ?? '...'} connections managed</p></div>
        <div className="flex gap-2">
          <button onClick={() => refetch()} className="px-3 py-2 bg-white/5 border border-white/10 rounded-lg text-gray-400 text-xs hover:bg-white/10">↻</button>
          <button className="px-4 py-2 bg-blue-600 text-white rounded-lg text-sm hover:bg-blue-700 flex items-center gap-2"><Plus size={14} />New Connection</button>
        </div>
      </motion.div>

      <div className="glass-card overflow-hidden">
        <div className="p-3 border-b border-white/5 flex gap-3">
          <div className="relative flex-1"><Search size={13} className="absolute left-3 top-1/2 -translate-y-1/2 text-gray-500" /><input value={search} onChange={e => setSearch(e.target.value)} placeholder="Search connections..." className="w-full pl-8 pr-3 py-2 bg-white/5 border border-white/10 rounded-lg text-white text-xs placeholder-gray-500 focus:outline-none focus:border-blue-500" /></div>
          <select value={protoFilter} onChange={e => setProtoFilter(e.target.value)} className="px-3 py-2 bg-white/5 border border-white/10 rounded-lg text-gray-400 text-xs"><option value="">All Protocols</option>{protocols.map(p => <option key={p} value={p}>{p}</option>)}</select>
          <select value={statusFilter} onChange={e => setStatusFilter(e.target.value)} className="px-3 py-2 bg-white/5 border border-white/10 rounded-lg text-gray-400 text-xs"><option value="">All Status</option><option value="connected">Connected</option><option value="degraded">Degraded</option><option value="disconnected">Disconnected</option></select>
        </div>

        {isLoading && <SkeletonTable rows={5} cols={7} />}
        {error && <div className="flex items-center justify-center py-16 text-red-400 gap-2"><AlertTriangle size={18} />{String(error)}</div>}
        {!isLoading && !error && connections.length === 0 && (
          <div className="flex flex-col items-center justify-center py-16 text-gray-500"><Link2 size={40} className="mb-3 opacity-30" /><p className="text-sm">No connections found</p></div>
        )}

        {!isLoading && !error && connections.length > 0 && (
          <table className="w-full text-xs"><thead><tr className="border-b border-white/5">{['Source','Destination','Protocol','Port','Status','Latency','Encryption'].map(h => <th key={h} className="text-left p-3 text-gray-500 font-medium">{h}</th>)}</tr></thead>
            <tbody>{connections.map((c, i) => (
              <motion.tr key={c.id || i} initial={{ opacity: 0 }} animate={{ opacity: 1 }} transition={{ delay: i * 0.03 }} className="border-b border-white/[0.02] hover:bg-white/[0.01] cursor-pointer">
                <td className="p-3 text-white font-medium">{c.source_id}</td>
                <td className="p-3 text-gray-400">{c.destination_id}</td>
                <td className="p-3"><span className="text-[10px] px-2 py-0.5 rounded-md bg-blue-500/10 text-blue-400 font-medium">{c.protocol}</span></td>
                <td className="p-3 text-gray-400">{c.port}</td>
                <td className="p-3"><span className={`inline-flex items-center gap-1.5 text-[11px] ${statusColor(c.status)}`}><span className={`w-1.5 h-1.5 rounded-full ${statusColor(c.status)}`} />{c.status || 'unknown'}</span></td>
                <td className="p-3 text-gray-400">{c.latency_ms ? `${c.latency_ms}ms` : '-'}</td>
                <td className="p-3 text-gray-500">{c.encryption || '-'}</td>
              </motion.tr>
            ))}</tbody></table>
        )}
      </div>
    </div>
  )
}
