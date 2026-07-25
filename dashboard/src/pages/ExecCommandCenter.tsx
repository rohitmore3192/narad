import { motion } from 'framer-motion'
import {
  Shield, TrendingUp,
  Clock, AlertTriangle, CheckCircle, XCircle, BrainCircuit, BarChart3,
  BellRing
} from 'lucide-react'

const readinessScores: any[] = []

const forecasts: any[] = []

const checklist: any[] = []

const escalationLevels: any[] = []

export function ExecCommandCenter() {
  const passed = checklist.filter(c => c.result === 'passed').length
  const total = checklist.length
  const healthScore = total > 0 ? Math.round((passed / total) * 100) : 0

  return (
    <div className="min-h-screen bg-[#0B1220]">
      <header className="h-14 glass border-b border-white/5 flex items-center justify-between px-6">
        <div className="flex items-center gap-3">
          <div className="w-8 h-8 rounded-lg bg-gradient-to-br from-blue-600 to-purple-600 flex items-center justify-center"><Shield size={16} className="text-white" /></div>
          <span className="text-white font-semibold text-sm">Executive Command Center</span>
        </div>
        <div className="flex items-center gap-4">
          <span className="text-xs text-gray-400">BOD: 09:00 IST</span>
          <span className="text-xs text-gray-400">EOD: 18:00 IST</span>
          <div className="flex items-center gap-2 px-3 py-1.5 rounded-full bg-green-500/10 border border-green-500/20">
            <div className="w-2 h-2 rounded-full bg-green-400 animate-pulse" />
            <span className="text-green-400 text-xs font-semibold">READY</span>
          </div>
        </div>
      </header>

      <main className="p-6 max-w-7xl mx-auto">
        {/* Health Overview */}
        <div className="grid grid-cols-2 md:grid-cols-4 lg:grid-cols-6 gap-3 mb-6">
          {readinessScores.length === 0 ? (
            <div className="col-span-full text-center py-8 text-gray-500 text-sm glass-card rounded-2xl">No data available</div>
          ) : (
            readinessScores.map(s => (
              <motion.div key={s.label} initial={{ opacity: 0, y: 10 }} animate={{ opacity: 1, y: 0 }} className="glass-card p-4">
                <div className="text-[10px] text-gray-500 uppercase tracking-wider mb-2">{s.label}</div>
                <div className="flex items-end justify-between">
                  <span className="text-2xl font-bold font-display" style={{ color: s.color }}>{s.value}</span>
                  <span className="text-[10px] text-gray-600">/100</span>
                </div>
                <div className="h-1 bg-white/5 rounded-full mt-2"><div className="h-full rounded-full transition-all" style={{ width: `${s.value}%`, background: s.color }} /></div>
              </motion.div>
            ))
          )}
        </div>

        <div className="grid grid-cols-1 lg:grid-cols-3 gap-6 mb-6">
          {/* BOD Checklist */}
          <motion.div initial={{ opacity: 0, y: 10 }} animate={{ opacity: 1, y: 0 }} className="glass-card p-5 lg:col-span-2">
            <div className="flex items-center justify-between mb-4">
              <h2 className="text-white font-semibold text-sm flex items-center gap-2"><CheckCircle size={16} className="text-green-400" />BOD Checklist</h2>
              <span className="text-xs text-gray-400">{total > 0 ? `${passed}/${total} passed • ${healthScore}% health` : 'No items'}</span>
            </div>
            <div className="space-y-1 max-h-64 overflow-y-auto">
              {checklist.length === 0 ? (
                <div className="text-center py-8 text-gray-500 text-sm">No data available</div>
              ) : (
                checklist.map((c, i) => (
                  <div key={i} className="flex items-center gap-3 px-3 py-2 rounded-lg hover:bg-white/[0.02] transition-all">
                    {c.result === 'passed' ? <CheckCircle size={14} className="text-green-400" /> :
                     c.result === 'warning' ? <AlertTriangle size={14} className="text-yellow-400" /> :
                     c.result === 'failed' ? <XCircle size={14} className="text-red-400" /> :
                     <Clock size={14} className="text-gray-500" />}
                    <span className="text-gray-300 text-xs flex-1">{c.task}</span>
                    <span className="text-[10px] text-gray-600">{c.category}</span>
                    <span className={`text-[10px] px-1.5 py-0.5 rounded ${
                      c.result === 'passed' ? 'bg-green-500/10 text-green-400' :
                      c.result === 'warning' ? 'bg-yellow-500/10 text-yellow-400' :
                      c.result === 'failed' ? 'bg-red-500/10 text-red-400' : 'bg-gray-500/10 text-gray-400'
                    }`}>{c.result}</span>
                  </div>
                ))
              )}
            </div>
          </motion.div>

          {/* Escalation Matrix */}
          <motion.div initial={{ opacity: 0, y: 10 }} animate={{ opacity: 1, y: 0 }} className="glass-card p-5">
            <h2 className="text-white font-semibold text-sm mb-4 flex items-center gap-2"><BellRing size={16} className="text-yellow-400" />Escalation Matrix</h2>
            <div className="space-y-2">
              {escalationLevels.length === 0 ? (
                <div className="text-center py-8 text-gray-500 text-sm">No escalation levels configured</div>
              ) : (
                escalationLevels.map(e => (
                  <div key={e.level} className="flex items-center gap-3 px-3 py-2 rounded-lg bg-white/[0.02]">
                    <span className="text-[10px] font-bold text-gray-500 w-4">L{e.level}</span>
                    <e.icon size={12} className="text-gray-500" />
                    <span className="text-gray-400 text-xs">{e.channel}</span>
                  </div>
                ))
              )}
            </div>
          </motion.div>
        </div>

        {/* Predictive Forecasts */}
        <motion.div initial={{ opacity: 0, y: 10 }} animate={{ opacity: 1, y: 0 }} className="glass-card p-5 mb-6">
          <h2 className="text-white font-semibold text-sm mb-4 flex items-center gap-2"><TrendingUp size={16} className="text-purple-400" />Predictive Analytics & Forecasts</h2>
          {forecasts.length === 0 ? (
            <div className="text-center py-8 text-gray-500 text-sm">No forecast data available.</div>
          ) : (
            <div className="overflow-x-auto">
              <table className="w-full text-xs">
                <thead><tr className="border-b border-white/5">{['Component','Metric','Current','Threshold','Days Until','Confidence','Status','Recommendation'].map(h => <th key={h} className="text-left p-2 text-gray-500 font-medium">{h}</th>)}</tr></thead>
                <tbody>
                  {forecasts.map((f, i) => (
                    <tr key={i} className="border-b border-white/[0.02] hover:bg-white/[0.01]">
                      <td className="p-2 text-white font-medium">{f.component}</td>
                      <td className="p-2 text-gray-400">{f.metric}</td>
                      <td className="p-2 text-gray-300">{f.current}</td>
                      <td className="p-2 text-gray-500">{f.threshold}</td>
                      <td className="p-2 text-gray-300">{f.days}d</td>
                      <td className="p-2 text-gray-400">{f.confidence}%</td>
                      <td className="p-2"><span className={`px-2 py-0.5 rounded-full text-[10px] ${
                        f.status === 'critical' ? 'bg-red-500/10 text-red-400' :
                        f.status === 'warning' ? 'bg-yellow-500/10 text-yellow-400' : 'bg-green-500/10 text-green-400'
                      }`}>{f.status}</span></td>
                      <td className="p-2 text-gray-500 max-w-xs truncate">{f.recommendation}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </motion.div>

        {/* Quick Actions */}
        <div className="grid grid-cols-2 md:grid-cols-4 gap-3">
          {[
            { label: 'Run BOD Checklist', icon: CheckCircle, color: '#22C55E' },
            { label: 'Generate EOD Report', icon: BarChart3, color: '#3B82F6' },
            { label: 'View Active Alerts', icon: BellRing, color: '#F59E0B' },
            { label: 'AI Health Analysis', icon: BrainCircuit, color: '#8B5CF6' },
          ].map(a => (
            <motion.button key={a.label} whileHover={{ scale: 1.02 }} whileTap={{ scale: 0.98 }}
              className="glass-card p-4 flex items-center gap-3 cursor-pointer">
              <a.icon size={18} style={{ color: a.color }} /><span className="text-white text-sm">{a.label}</span>
            </motion.button>
          ))}
        </div>
      </main>
    </div>
  )
}
