import { useState } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { motion } from 'framer-motion'
import {
  ShoppingBag, Search, Download,
  Database, Activity, Globe, Box, MessageCircle
} from 'lucide-react'

async function apiV2<T>(path: string, opts?: { method?: string; body?: unknown }): Promise<T> {
  const t = localStorage.getItem('narad_token')
  const headers: Record<string, string> = { 'Content-Type': 'application/json' }
  if (t) headers['Authorization'] = `Bearer ${t}`
  const res = await fetch(`${path}`, { method: opts?.method || 'GET', headers, body: opts?.body ? JSON.stringify(opts.body) : undefined })
  if (!res.ok) { const e = await res.json().catch(() => ({})); throw new Error(e.error || `HTTP ${res.status}`) }
  return res.json()
}

const categoryIcons: Record<string, any> = {
  database: Database,
  monitoring: Activity,
  infrastructure: Box,
  web: Globe,
  messaging: MessageCircle,
}

export function MarketplacePage() {
  const [search, setSearch] = useState('')
  const [category, setCategory] = useState('')
  const queryClient = useQueryClient()

  const { data, isLoading } = useQuery({
    queryKey: ['marketplace', search, category],
    queryFn: async () => {
      const qs = new URLSearchParams()
      if (search) qs.set('search', search)
      if (category) qs.set('category', category)
      const res = await apiV2<{ data: any[]; count: number; total: number; categories: string[] }>('/api/v2/marketplace/catalog?' + qs.toString())
      return res
    },
  })

  const installMut = useMutation({
    mutationFn: async ({ itemId, serverId }: { itemId: string; serverId: string }) => {
      return apiV2('/api/v2/marketplace/install', {
        method: 'POST',
        body: JSON.stringify({ item_id: itemId, server_id: serverId }),
      })
    },
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['marketplace'] }),
  })

  const items = data?.data || []
  const categories = data?.categories || []

  const handleInstall = (itemId: string) => {
    const serverId = prompt('Target server ID (or leave empty for default):')
    if (serverId !== null) {
      installMut.mutate({ itemId, serverId: serverId || 'default' })
    }
  }

  return (
    <div className="p-6 space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold text-white flex items-center gap-3">
            <ShoppingBag size={28} className="text-emerald-400" />
            Infrastructure Marketplace
          </h1>
          <p className="text-gray-400 mt-1">One-click install infrastructure components</p>
        </div>
        <div className="text-xs text-gray-500 bg-emerald-500/10 border border-emerald-500/20 px-3 py-1.5 rounded-full">
          {data?.total || 0} items available
        </div>
      </div>

      <div className="flex gap-3">
        <div className="relative flex-1">
          <Search size={16} className="absolute left-3 top-1/2 -translate-y-1/2 text-gray-500" />
          <input type="text" placeholder="Search marketplace..." value={search}
            onChange={e => setSearch(e.target.value)}
            className="w-full pl-10 pr-4 py-2.5 bg-gray-800 border border-gray-700 rounded-lg text-gray-200 text-sm focus:outline-none focus:border-emerald-500" />
        </div>
      </div>

      <div className="flex gap-2 flex-wrap">
        <button onClick={() => setCategory('')}
          className={`px-3 py-1.5 rounded-lg text-xs transition-all ${!category ? 'bg-emerald-600 text-white' : 'bg-gray-800 text-gray-400 hover:text-white'}`}>
          All
        </button>
        {categories.map((c: string) => (
          <button key={c} onClick={() => setCategory(c)}
            className={`px-3 py-1.5 rounded-lg text-xs capitalize transition-all flex items-center gap-1.5 ${category === c ? 'bg-emerald-600 text-white' : 'bg-gray-800 text-gray-400 hover:text-white'}`}>
            {c}
          </button>
        ))}
      </div>

      {isLoading ? (
        <div className="text-gray-400 text-center py-12">Loading catalog...</div>
      ) : items.length === 0 ? (
        <div className="text-center py-12 glass rounded-xl border border-white/5">
          <ShoppingBag size={48} className="text-gray-600 mx-auto mb-3" />
          <p className="text-gray-400">No items found</p>
        </div>
      ) : (
        <div className="grid sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-4">
          {items.map((item: any) => {
            const Icon = categoryIcons[item.category] || Box
            return (
              <motion.div key={item.id} initial={{ opacity: 0, y: 10 }} animate={{ opacity: 1, y: 0 }}
                className="glass rounded-xl border border-white/5 p-5 hover:border-emerald-500/30 transition-all group">
                <div className="flex items-start justify-between mb-3">
                  <div className="w-10 h-10 rounded-lg bg-emerald-500/10 flex items-center justify-center">
                    <Icon size={20} className="text-emerald-400" />
                  </div>
                  <span className="text-[10px] px-2 py-0.5 rounded-full bg-gray-800 text-gray-400 capitalize">{item.category}</span>
                </div>

                <h3 className="text-white font-medium text-sm mb-1">{item.name}</h3>
                <p className="text-gray-500 text-xs mb-3 line-clamp-2">{item.description}</p>

                <div className="flex items-center gap-1.5 flex-wrap mb-4">
                  {item.tags?.slice(0, 3).map((tag: string) => (
                    <span key={tag} className="text-[10px] px-1.5 py-0.5 rounded bg-gray-800 text-gray-500">{tag}</span>
                  ))}
                </div>

                <div className="flex items-center justify-between">
                  <span className="text-xs text-gray-600">v{item.version}</span>
                  <button onClick={() => handleInstall(item.id)}
                    disabled={installMut.isPending}
                    className="px-3 py-1.5 bg-emerald-600 hover:bg-emerald-700 disabled:opacity-50 text-white rounded-lg text-xs flex items-center gap-1.5 transition-colors">
                    <Download size={12} />
                    Install
                  </button>
                </div>
              </motion.div>
            )
          })}
        </div>
      )}
    </div>
  )
}


