import { useState } from 'react'
import { motion } from 'framer-motion'
import {
  BrainCircuit, Search, BarChart3, Bot
} from 'lucide-react'

const agents: any[] = []

export function AgentExplorerPage() {
  const [selected, setSelected] = useState<any>(null)
  const [search, setSearch] = useState('')

  const filtered = search ? agents.filter((a: any) => a.name.toLowerCase().includes(search.toLowerCase()) || a.role.toLowerCase().includes(search.toLowerCase())) : agents

  return (
    <div className="flex h-[calc(100vh-8rem)] gap-0 bg-gray-900/80 border border-gray-800/50 rounded-2xl overflow-hidden">
      {/* Agent List */}
      <div className="w-80 border-r border-gray-800/50 flex flex-col">
        <div className="p-4 border-b border-gray-800/50">
          <h2 className="text-white font-bold text-sm flex items-center gap-2 mb-3"><BrainCircuit size={16} className="text-purple-400" />AI Agents</h2>
          <div className="relative">
            <Search size={13} className="absolute left-3 top-1/2 -translate-y-1/2 text-gray-500" />
            <input value={search} onChange={e => setSearch(e.target.value)} placeholder="Search agents..." className="w-full pl-8 pr-3 py-2 bg-gray-800 border border-gray-700 rounded-lg text-white text-xs placeholder-gray-500 focus:outline-none focus:border-purple-500 transition-all" />
          </div>
        </div>
        <div className="flex-1 overflow-y-auto p-2 space-y-1">
          {filtered.length === 0 ? (
            <div className="text-center py-12 text-gray-500 text-sm">No agents configured</div>
          ) : (
            filtered.map((a: any) => (
              <motion.button key={a.id} whileHover={{ x: 3 }} onClick={() => setSelected(a)} className={`flex items-center gap-3 w-full text-left px-3 py-2.5 rounded-lg text-sm transition-all ${selected?.id === a.id ? 'bg-purple-500/10 text-purple-400' : 'text-gray-300 hover:bg-gray-800/50'}`}>
                <div className={`w-8 h-8 rounded-lg ${a.bg} flex items-center justify-center`}><a.icon size={16} className={a.color} /></div>
                <div>
                  <div className="font-medium">{a.name}</div>
                  <div className="text-[10px] text-gray-500">{a.role}</div>
                </div>
              </motion.button>
            ))
          )}
        </div>
      </div>

      {/* Agent Detail */}
      <div className="flex-1 overflow-y-auto p-6">
        {selected ? (
          <motion.div key={selected.id} initial={{ opacity: 0, y: 8 }} animate={{ opacity: 1, y: 0 }} className="space-y-6">
            <div className="flex items-center gap-4">
              <div className={`w-14 h-14 rounded-2xl ${selected.bg} flex items-center justify-center`}><selected.icon size={28} className={selected.color} /></div>
              <div>
                <h1 className="text-2xl font-bold text-white">{selected.name}</h1>
                <p className="text-gray-400 text-sm">{selected.role}</p>
              </div>
            </div>

            <div className="bg-gray-800/30 rounded-2xl p-5">
              <h3 className="text-white font-medium text-sm mb-2 flex items-center gap-2"><Bot size={14} className="text-purple-400" />Mission</h3>
              <p className="text-gray-300 text-sm leading-relaxed">{selected.mission}</p>
            </div>

            <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
              <div className="bg-gray-800/30 rounded-2xl p-5">
                <h3 className="text-white font-medium text-sm mb-3">Events Consumed</h3>
                <div className="space-y-1.5">{selected.events.map((e: string) => <div key={e} className="flex items-center gap-2 text-gray-300 text-xs"><span className="w-1.5 h-1.5 rounded-full bg-purple-500" />{e}</div>)}</div>
              </div>
              <div className="bg-gray-800/30 rounded-2xl p-5">
                <h3 className="text-white font-medium text-sm mb-3">Actions Performed</h3>
                <div className="space-y-1.5">{selected.actions.map((a: string) => <div key={a} className="flex items-center gap-2 text-gray-300 text-xs"><span className="w-1.5 h-1.5 rounded-full bg-green-500" />{a}</div>)}</div>
              </div>
              <div className="bg-gray-800/30 rounded-2xl p-5">
                <h3 className="text-white font-medium text-sm mb-3">Knowledge Sources</h3>
                <div className="space-y-1.5">{selected.knowledge.map((k: string) => <div key={k} className="flex items-center gap-2 text-gray-300 text-xs"><span className="w-1.5 h-1.5 rounded-full bg-blue-500" />{k}</div>)}</div>
              </div>
              <div className="bg-gray-800/30 rounded-2xl p-5">
                <h3 className="text-white font-medium text-sm mb-3">Connected Modules</h3>
                <div className="flex flex-wrap gap-2">{selected.modules.map((m: string) => <span key={m} className="px-2 py-1 bg-gray-700/50 rounded-lg text-xs text-gray-300">{m}</span>)}</div>
              </div>
            </div>

            <div className="bg-gray-800/30 rounded-2xl p-5">
              <h3 className="text-white font-medium text-sm mb-3 flex items-center gap-2"><BarChart3 size={14} className="text-green-400" />Performance Metrics</h3>
              <div className="grid grid-cols-2 md:grid-cols-4 gap-4">
                {Object.entries(selected.metrics).map(([key, val]) => (
                  <div key={key}>
                    <div className="text-[10px] text-gray-500 uppercase tracking-wider mb-1">{key.replace(/([A-Z])/g, ' $1').trim()}</div>
                    <div className="text-green-400 font-bold text-sm">{String(val)}</div>
                  </div>
                ))}
              </div>
            </div>
          </motion.div>
        ) : (
          <div className="flex items-center justify-center h-full text-gray-500 text-sm">Select an agent to view details</div>
        )}
      </div>
    </div>
  )
}
