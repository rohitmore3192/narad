import { motion } from 'framer-motion'
import { useNavigate } from 'react-router-dom'
import {
  BookOpen, Search, Zap, Cpu, Shield, Network, Server,
  Code2, Wrench, GraduationCap, Bug, FileText, BookMarked,
  TrendingUp, Layers, Activity, BrainCircuit, GitBranch,
  Clock, Sparkles
} from 'lucide-react'

const stats = [
  { icon: FileText, label: 'Total Documents', value: '0', color: 'text-blue-400' },
  { icon: BookMarked, label: 'Modules', value: '0', color: 'text-purple-400' },
  { icon: Code2, label: 'APIs', value: '0', color: 'text-green-400' },
  { icon: Server, label: 'Servers', value: '0', color: 'text-yellow-400' },
  { icon: BrainCircuit, label: 'AI Agents', value: '0', color: 'text-pink-400' },
  { icon: Activity, label: 'Doc Coverage', value: '0%', color: 'text-emerald-400' },
  { icon: Sparkles, label: 'AI Knowledge Score', value: '0/100', color: 'text-violet-400' },
  { icon: TrendingUp, label: 'Readiness', value: '0%', color: 'text-cyan-400' },
]

const quickNav = [
  { icon: BookOpen, label: 'Product Overview', desc: 'Vision, scope, roadmap', to: '#', color: 'from-blue-500 to-cyan-500' },
  { icon: Layers, label: 'Architecture', desc: 'HLD, ADRs, system design', to: '#', color: 'from-purple-500 to-pink-500' },
  { icon: Cpu, label: 'AI Agents', desc: '13 specialized AI agents', to: '#', color: 'from-pink-500 to-rose-500' },
  { icon: Code2, label: 'APIs & SDK', desc: '200+ endpoints, 6 SDKs', to: '#', color: 'from-green-500 to-emerald-500' },
  { icon: Shield, label: 'Security', desc: 'mTLS, RBAC, certs', to: '#', color: 'from-yellow-500 to-orange-500' },
  { icon: Wrench, label: 'Troubleshooting', desc: 'Error guides, runbooks', to: '/troubleshooting', color: 'from-red-500 to-pink-500' },
  { icon: GraduationCap, label: 'Learning Center', desc: 'Structured paths', to: '#', color: 'from-indigo-500 to-purple-500' },
  { icon: Bug, label: 'FAQ', desc: '30+ answered questions', to: '/faq', color: 'from-teal-500 to-green-500' },
]

const architectureViews = [
  { id: 'logical', icon: Layers, label: 'Logical', desc: 'Products → Services → Dependencies' },
  { id: 'physical', icon: Server, label: 'Physical', desc: 'Data Centers → Servers → Apps' },
  { id: 'network', icon: Network, label: 'Network', desc: 'Agents → Tunnels → Destinations' },
  { id: 'ai', icon: BrainCircuit, label: 'AI Architecture', desc: 'LLM → Orchestrator → Agents' },
  { id: 'deployment', icon: GitBranch, label: 'Deployment', desc: 'Dev → Staging → Production' },
  { id: 'security', icon: Shield, label: 'Security', desc: 'Auth → Certs → Encryption → Audit' },
]

const modules: any[] = []

export function InteractiveKBDashboard() {
  const navigate = useNavigate()

  return (
    <div className="min-h-screen bg-gray-950">
      {/* Hero */}
      <motion.div initial={{ opacity: 0 }} animate={{ opacity: 1 }} className="relative overflow-hidden bg-gradient-to-b from-gray-900 to-gray-950 border-b border-gray-800">
        <div className="absolute inset-0 bg-[linear-gradient(rgba(59,130,246,0.05)_1px,transparent_1px),linear-gradient(90deg,rgba(59,130,246,0.05)_1px,transparent_1px)] bg-[size:64px_64px]" />
        <div className="max-w-6xl mx-auto px-6 py-16 relative z-10">
          <motion.div initial={{ y: 20, opacity: 0 }} animate={{ y: 0, opacity: 1 }} transition={{ delay: 0.1 }} className="flex items-center gap-3 mb-6">
            <div className="w-14 h-14 rounded-2xl bg-gradient-to-br from-blue-600 to-purple-600 flex items-center justify-center shadow-xl shadow-blue-500/20">
              <BookOpen size={28} className="text-white" />
            </div>
            <div>
              <h1 className="text-4xl font-bold text-white tracking-tight">Narad Knowledge Base</h1>
              <p className="text-gray-400 text-sm mt-1">The Digital Brain of Narad — Single Source of Truth</p>
            </div>
          </motion.div>

          <motion.div initial={{ y: 20, opacity: 0 }} animate={{ y: 0, opacity: 1 }} transition={{ delay: 0.2 }} className="flex items-center gap-3 text-sm text-gray-400 mb-6">
            <span className="flex items-center gap-1"><Clock size={14} /> v1.0.0-rc1</span>
            <span>•</span>
            <span>Build 2026-07-18</span>
            <span>•</span>
            <span className="flex items-center gap-1"><Activity size={14} className="text-green-400" /> 0 documents</span>
            <span>•</span>
            <span className="flex items-center gap-1"><Sparkles size={14} className="text-purple-400" /> AI-indexed</span>
          </motion.div>

          <motion.div initial={{ y: 20, opacity: 0 }} animate={{ y: 0, opacity: 1 }} transition={{ delay: 0.3 }} className="relative">
            <Search size={18} className="absolute left-4 top-1/2 -translate-y-1/2 text-gray-500" />
            <input placeholder='Search the Knowledge Base... "How does tunnel multiplexing work?", "Show Ganesh architecture", "Explain mTLS"' className="w-full pl-12 pr-4 py-4 bg-gray-900/80 border border-gray-700 rounded-2xl text-white text-sm placeholder-gray-500 focus:outline-none focus:border-blue-500 focus:ring-1 focus:ring-blue-500/30 transition-all" />
            <kbd className="absolute right-4 top-1/2 -translate-y-1/2 px-2 py-1 text-[10px] text-gray-500 bg-gray-800 rounded border border-gray-700">Ctrl+K</kbd>
          </motion.div>
        </div>
      </motion.div>

      <div className="max-w-6xl mx-auto px-6 py-8">
        {/* Stats */}
        <motion.div initial={{ opacity: 0 }} animate={{ opacity: 1 }} transition={{ delay: 0.4 }} className="grid grid-cols-2 md:grid-cols-4 gap-3 mb-8">
          {stats.map((s, i) => (
            <motion.div key={s.label} initial={{ opacity: 0, y: 10 }} animate={{ opacity: 1, y: 0 }} transition={{ delay: 0.4 + i * 0.03 }} className="bg-gray-900/80 border border-gray-800/50 rounded-xl p-4">
              <div className="flex items-center gap-2 mb-1">
                <s.icon size={14} className={s.color} />
                <span className="text-gray-500 text-[10px] uppercase tracking-wider">{s.label}</span>
              </div>
              <div className={`text-xl font-bold ${s.color}`}>{s.value}</div>
            </motion.div>
          ))}
        </motion.div>

        {/* Quick Nav */}
        <motion.div initial={{ opacity: 0 }} animate={{ opacity: 1 }} transition={{ delay: 0.5 }} className="mb-8">
          <h2 className="text-white font-semibold text-sm mb-4 flex items-center gap-2"><Zap size={16} className="text-yellow-400" />Quick Navigation</h2>
          <div className="grid grid-cols-2 md:grid-cols-4 gap-3">
            {quickNav.map((item, i) => (
              <motion.button key={item.label} initial={{ opacity: 0, y: 10 }} animate={{ opacity: 1, y: 0 }} transition={{ delay: 0.5 + i * 0.03 }} whileHover={{ scale: 1.02, y: -2 }} whileTap={{ scale: 0.98 }} onClick={() => item.to.startsWith('/') ? navigate(item.to) : null} className={`bg-gray-900/80 border border-gray-800/50 rounded-2xl p-4 text-left hover:border-gray-700 transition-all group relative overflow-hidden`}>
                <div className={`absolute top-0 right-0 w-16 h-16 bg-gradient-to-br ${item.color} opacity-10 rounded-bl-full`} />
                <item.icon size={20} className="text-gray-300 mb-3 group-hover:scale-110 transition-transform relative z-10" />
                <div className="text-white font-medium text-sm relative z-10">{item.label}</div>
                <div className="text-gray-500 text-xs mt-0.5 relative z-10">{item.desc}</div>
              </motion.button>
            ))}
          </div>
        </motion.div>

        {/* Architecture Explorer */}
        <motion.div initial={{ opacity: 0 }} animate={{ opacity: 1 }} transition={{ delay: 0.6 }} className="mb-8">
          <h2 className="text-white font-semibold text-sm mb-4 flex items-center gap-2"><Layers size={16} className="text-purple-400" />Interactive Architecture Explorer</h2>
          <div className="grid grid-cols-2 md:grid-cols-3 lg:grid-cols-6 gap-3">
            {architectureViews.map((v, i) => (
              <motion.button key={v.id} initial={{ opacity: 0, y: 10 }} animate={{ opacity: 1, y: 0 }} transition={{ delay: 0.6 + i * 0.04 }} whileHover={{ scale: 1.03, y: -2 }} className="bg-gray-900/80 border border-gray-800/50 rounded-2xl p-4 text-center hover:border-gray-700 transition-all group">
                <v.icon size={22} className="text-gray-400 group-hover:text-white mx-auto mb-2 transition-colors" />
                <div className="text-white text-xs font-medium">{v.label}</div>
                <div className="text-gray-600 text-[10px] mt-0.5">{v.desc}</div>
              </motion.button>
            ))}
          </div>
        </motion.div>

        {/* Module Matrix */}
        <motion.div initial={{ opacity: 0 }} animate={{ opacity: 1 }} transition={{ delay: 0.7 }} className="mb-8">
          <h2 className="text-white font-semibold text-sm mb-4 flex items-center gap-2"><GitBranch size={16} className="text-green-400" />Module Overview ({modules.length} Modules)</h2>
          <div className="bg-gray-900/80 border border-gray-800/50 rounded-2xl overflow-hidden">
            {modules.length === 0 ? (
              <div className="text-center py-12 text-gray-500 text-sm">No modules available.</div>
            ) : (
              <div className="overflow-x-auto">
                <table className="w-full text-xs">
                  <thead>
                    <tr className="border-b border-gray-800">
                      <th className="text-left p-3 text-gray-400 font-medium">Module</th>
                      <th className="text-left p-3 text-gray-400 font-medium">Sprint</th>
                      <th className="text-left p-3 text-gray-400 font-medium">APIs</th>
                      <th className="text-left p-3 text-gray-400 font-medium">Tables</th>
                      <th className="text-left p-3 text-gray-400 font-medium">AI Agents</th>
                      <th className="text-left p-3 text-gray-400 font-medium">Status</th>
                    </tr>
                  </thead>
                  <tbody>
                    {modules.map((m: any, i: number) => (
                      <motion.tr key={m.name} initial={{ opacity: 0 }} animate={{ opacity: 1 }} transition={{ delay: 0.7 + i * 0.01 }} className="border-b border-gray-800/30 last:border-0 hover:bg-gray-800/30 transition-all cursor-pointer">
                        <td className="p-3 text-white font-medium">{m.name}</td>
                        <td className="p-3 text-gray-500">{m.sprint}</td>
                        <td className="p-3 text-blue-400">{m.apis}</td>
                        <td className="p-3 text-purple-400">{m.tables}</td>
                        <td className="p-3">
                          <div className="flex gap-1">
                            {m.agents.length > 0 ? m.agents.map((a: string) => (
                              <span key={a} className="px-1.5 py-0.5 bg-pink-500/10 text-pink-400 rounded text-[10px]">{a}</span>
                            )) : <span className="text-gray-600">—</span>}
                          </div>
                        </td>
                        <td className="p-3">
                          <span className={`px-2 py-0.5 rounded-full text-[10px] ${
                            m.status === 'Complete' ? 'bg-green-500/10 text-green-400' :
                            m.status === 'Beta' ? 'bg-yellow-500/10 text-yellow-400' :
                            'bg-gray-500/10 text-gray-400'
                          }`}>{m.status}</span>
                        </td>
                      </motion.tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </div>
        </motion.div>

        {/* Footer */}
        <motion.div initial={{ opacity: 0 }} animate={{ opacity: 1 }} transition={{ delay: 1 }} className="text-center py-8 border-t border-gray-800">
          <p className="text-gray-600 text-xs">
            Narad Knowledge Base — The Digital Brain of Narad — Single Source of Truth
          </p>
          <p className="text-gray-700 text-[10px] mt-1">
            0 documents • 0 modules • 0 APIs • 0 database tables • 0 AI agents
          </p>
        </motion.div>
      </div>
    </div>
  )
}
