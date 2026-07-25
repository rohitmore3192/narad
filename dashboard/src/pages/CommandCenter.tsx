import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { motion, AnimatePresence } from 'framer-motion'
import {
  Server, Activity, Shield, BrainCircuit,
  ChevronRight, Sparkles, AlertTriangle,
  Network, Layers
} from 'lucide-react'
import { useAuth } from '../auth/AuthContext'

const topologyNodes: any[] = []

const timelineEvents: any[] = []

export function CommandCenter() {
  const { user } = useAuth()
  const navigate = useNavigate()
  const [selected, setSelected] = useState<string | null>(null)
  const [inspectorOpen, setInspectorOpen] = useState(false)

  return (
    <div className="min-h-screen bg-narad-bg flex flex-col">
      {/* ─── Header ───────────────────────────────── */}
      <header className="h-14 glass border-b border-white/5 flex items-center justify-between px-4 shrink-0 z-20">
        <div className="flex items-center gap-3">
          <div className="w-8 h-8 rounded-lg bg-gradient-to-br from-blue-500 to-purple-600 flex items-center justify-center">
            <Shield size={16} className="text-white" />
          </div>
          <span className="text-white font-semibold text-sm font-display tracking-tight">Narad Command Center</span>
        </div>
        <div className="flex items-center gap-3">
          <div className="flex items-center gap-2 px-3 py-1.5 rounded-full bg-green-500/10 border border-green-500/20">
            <div className="w-2 h-2 rounded-full bg-green-400 pulse-healthy" />
            <span className="text-green-400 text-xs font-display font-medium">0/100</span>
          </div>
          <div className="text-right">
            <div className="text-white text-xs font-medium font-display">{user?.username}</div>
            <div className="text-gray-500 text-[10px]">Super Admin</div>
          </div>
          <div className="w-7 h-7 rounded-full bg-gradient-to-br from-blue-500 to-purple-600 flex items-center justify-center text-white text-[10px] font-bold">{user?.username?.charAt(0)}</div>
        </div>
      </header>

      <div className="flex-1 flex overflow-hidden">
        {/* ─── Left Nav ────────────────────────────── */}
        <nav className="w-15 glass border-r border-white/5 flex flex-col items-center py-3 gap-1 shrink-0 z-10">
          <NavIcon icon={Layers} label="Dashboard" active onClick={() => navigate('/')} />
          <NavIcon icon={Server} label="Servers" onClick={() => navigate('/servers')} />
          <NavIcon icon={Network} label="Connections" onClick={() => navigate('/connections')} />
          <NavIcon icon={BrainCircuit} label="AI" onClick={() => navigate('/ai')} />
          <NavIcon icon={Activity} label="Monitoring" onClick={() => navigate('/dashboard')} />
          <div className="flex-1" />
          <NavIcon icon={Shield} label="Security" onClick={() => navigate('/alerts')} />
        </nav>

        {/* ─── Main Workspace ──────────────────────── */}
        <main className="flex-1 overflow-y-auto p-5">
          {/* AI Insight Banner */}
          <motion.div initial={{ opacity: 0, y: -10 }} animate={{ opacity: 1, y: 0 }} className="mb-5 p-4 rounded-2xl bg-gradient-to-r from-purple-500/5 to-blue-500/5 border border-purple-500/10 flex items-center gap-4">
            <div className="w-8 h-8 rounded-lg bg-purple-500/10 flex items-center justify-center"><BrainCircuit size={16} className="text-purple-400" /></div>
            <div className="flex-1">
              <div className="text-white text-sm font-medium">AI Observation</div>
              <div className="text-gray-400 text-xs">Connect infrastructure to receive AI-powered insights.</div>
            </div>
            <span className="text-[10px] text-purple-400 px-2 py-1 bg-purple-500/10 rounded-full">AI Ready</span>
          </motion.div>

          {/* Metrics Row */}
          <div className="grid grid-cols-4 gap-3 mb-5">
            <MetricCard icon={Server} label="Servers Online" value="0/0" trend="—" color="#22C55E" />
            <MetricCard icon={Activity} label="Health Score" value="0" trend="—" color="#3B82F6" suffix="/100" />
            <MetricCard icon={Network} label="Active Tunnels" value="0" trend="—" color="#8B5CF6" />
            <MetricCard icon={AlertTriangle} label="Active Alerts" value="0" trend="—" color="#F59E0B" />
          </div>

          {/* Digital Twin Topology */}
          <motion.div initial={{ opacity: 0, y: 10 }} animate={{ opacity: 1, y: 0 }} transition={{ delay: 0.1 }} className="glass-card p-5 mb-5">
            <h2 className="text-white font-display font-semibold text-sm mb-4 flex items-center gap-2"><Layers size={16} className="text-blue-400" />Digital Twin — Live Infrastructure Topology</h2>
            <div className="space-y-0">
              {topologyNodes.length === 0 ? (
                <div className="text-center py-8 text-gray-500 text-sm">No topology data available.</div>
              ) : (
                topologyNodes.map((dc) => (
                  <div key={dc.id}>
                    <button onClick={() => { setSelected(selected === dc.id ? null : dc.id); setInspectorOpen(true) }} className={`w-full flex items-center gap-3 px-3 py-2 rounded-xl text-left transition-all ${selected === dc.id ? 'bg-white/5 border border-white/10' : 'hover:bg-white/[0.02]'}`}>
                      <div className={`w-2 h-2 rounded-full ${dc.status === 'healthy' ? 'bg-green-400 pulse-healthy' : 'bg-yellow-400 pulse-warning'}`} />
                      <span className="text-white text-sm font-medium font-display">{dc.label}</span>
                      <span className="text-gray-500 text-[10px] ml-auto">{dc.children?.length || 0} nodes</span>
                      <ChevronRight size={14} className={`text-gray-500 transition-transform ${selected === dc.id ? 'rotate-90' : ''}`} />
                    </button>
                    <AnimatePresence>
                      {selected === dc.id && dc.children && (
                        <motion.div initial={{ height: 0, opacity: 0 }} animate={{ height: 'auto', opacity: 1 }} exit={{ height: 0, opacity: 0 }} className="overflow-hidden">
                          {dc.children.map((child: any) => (
                            <div key={child.id} className="ml-8 pl-4 border-l border-white/5 py-2">
                              <div className="flex items-center gap-3">
                                <div className={`w-1.5 h-1.5 rounded-full ${child.status === 'healthy' ? 'bg-green-400' : 'bg-yellow-400'}`} />
                                <div>
                                  <div className="text-gray-300 text-xs font-medium">{child.label}</div>
                                  <div className="text-gray-500 text-[10px]">{child.type} {child.metric && `• ${child.metric}`}</div>
                                </div>
                                <span className={`text-[9px] px-1.5 py-0.5 rounded-full ml-auto ${child.status === 'healthy' ? 'bg-green-500/10 text-green-400' : 'bg-yellow-500/10 text-yellow-400'}`}>{child.status}</span>
                              </div>
                            </div>
                          ))}
                        </motion.div>
                      )}
                    </AnimatePresence>
                  </div>
                ))
              )}
            </div>
          </motion.div>
        </main>

        {/* ─── Right Inspector ─────────────────────── */}
        <AnimatePresence>
          {inspectorOpen && (
            <motion.aside initial={{ width: 0, opacity: 0 }} animate={{ width: 380, opacity: 1 }} exit={{ width: 0, opacity: 0 }} className="glass border-l border-white/5 overflow-y-auto shrink-0">
              <InspectorPanel nodeId={selected} onClose={() => setInspectorOpen(false)} />
            </motion.aside>
          )}
        </AnimatePresence>
      </div>

      {/* ─── Bottom Timeline ──────────────────────── */}
      <div className="h-10 glass border-t border-white/5 flex items-center px-4 gap-4 shrink-0 overflow-hidden">
        <span className="text-[10px] text-gray-500 font-display uppercase tracking-wider shrink-0">Activity</span>
        <div className="flex gap-6 overflow-x-auto">
          {timelineEvents.length === 0 ? (
            <span className="text-gray-600 text-[10px]">No events recorded</span>
          ) : (
            timelineEvents.map((e: any, i: number) => (
              <div key={i} className="flex items-center gap-2 shrink-0">
                <div className={`timeline-dot ${e.type}`} />
                <span className="text-gray-400 text-[10px] whitespace-nowrap">{e.text}</span>
                <span className="text-gray-600 text-[9px]">{e.time}</span>
              </div>
            ))
          )}
        </div>
      </div>

      {/* ─── AI Copilot FAB ──────────────────────── */}
      <motion.button whileHover={{ scale: 1.05 }} whileTap={{ scale: 0.95 }} onClick={() => navigate('/ai-ask')} className="fixed bottom-14 right-4 w-12 h-12 rounded-2xl bg-gradient-to-br from-purple-600 to-blue-600 flex items-center justify-center shadow-xl shadow-purple-500/20 z-30">
        <Sparkles size={20} className="text-white" />
      </motion.button>
    </div>
  )
}

function NavIcon({ icon: Icon, label, active, onClick }: { icon: any; label: string; active?: boolean; onClick?: () => void }) {
  return (
    <motion.button whileHover={{ scale: 1.1 }} whileTap={{ scale: 0.9 }} onClick={onClick} className={`nav-item ${active ? 'active' : ''}`}>
      <Icon size={18} />
      <span className="tooltip">{label}</span>
    </motion.button>
  )
}

function MetricCard({ icon: Icon, label, value, trend, color, suffix = '' }: { icon: any; label: string; value: string; trend: string; color: string; suffix?: string }) {
  return (
    <motion.div whileHover={{ scale: 1.02, y: -1 }} className="glass-card p-4">
      <div className="flex items-center gap-2 mb-3">
        <Icon size={14} style={{ color }} />
        <span className="text-gray-500 text-[10px] uppercase tracking-wider font-display">{label}</span>
      </div>
      <div className="flex items-end justify-between">
        <span className="text-2xl font-bold font-display text-white">{value}<span className="text-sm text-gray-500">{suffix}</span></span>
        <span className={`text-xs font-display ${trend.startsWith('+') || trend.startsWith('↑') ? 'text-green-400' : trend.startsWith('↓') ? 'text-green-400' : trend === '—' ? 'text-gray-500' : 'text-red-400'}`}>{trend}</span>
      </div>
    </motion.div>
  )
}

function InspectorPanel({ onClose }: { nodeId: string | null; onClose: () => void }) {
  const tabs = ['Overview', 'Metrics', 'Config', 'AI', 'Docs']
  const [tab, setTab] = useState('Overview')

  return (
    <div className="p-4">
      <div className="flex items-center justify-between mb-4">
        <h3 className="text-white font-display font-semibold text-sm">Inspector</h3>
        <button onClick={onClose} className="text-gray-500 hover:text-gray-300 text-xs">✕</button>
      </div>
      <div className="flex gap-1 mb-4 border-b border-white/5">
        {tabs.map(t => <button key={t} onClick={() => setTab(t)} className={`inspector-tab ${tab === t ? 'active' : ''}`}>{t}</button>)}
      </div>
      {tab === 'Overview' && (
        <div className="space-y-3">
          <div className="glass-card p-4">
            <div className="text-gray-500 text-[10px] uppercase tracking-wider mb-2">Status</div>
            <div className="flex items-center gap-2"><div className="w-2 h-2 rounded-full bg-gray-600" /><span className="text-gray-500 text-sm font-display font-medium">Unknown</span></div>
          </div>
          <div className="glass-card p-4">
            <div className="text-gray-500 text-[10px] uppercase tracking-wider mb-2">Resources</div>
            <div className="space-y-2">
              <div className="flex justify-between text-xs"><span className="text-gray-400">CPU</span><span className="text-white font-display">0%</span></div>
              <div className="h-1 bg-white/5 rounded-full"><div className="h-full w-[0%] rounded-full bg-gradient-to-r from-blue-500 to-cyan-500" /></div>
              <div className="flex justify-between text-xs"><span className="text-gray-400">RAM</span><span className="text-white font-display">0%</span></div>
              <div className="h-1 bg-white/5 rounded-full"><div className="h-full w-[0%] rounded-full bg-gradient-to-r from-yellow-500 to-orange-500" /></div>
            </div>
          </div>
        </div>
      )}
      {tab === 'AI' && (
        <div className="glass-card p-4">
          <div className="flex items-center gap-2 mb-3"><BrainCircuit size={14} className="text-purple-400" /><span className="text-purple-400 text-xs font-display">AI Analysis</span></div>
          <div className="text-gray-300 text-xs leading-relaxed">No data available for analysis. Connect infrastructure to enable AI monitoring.</div>
        </div>
      )}
    </div>
  )
}
