import { motion } from 'framer-motion'
import {
  TrendingUp, Zap, ArrowUp, ArrowDown, BarChart3,
} from 'lucide-react'

const insights: any[] = []

const predictions: any[] = []

const trends: any[] = []

export function AIInsightPage() {
  return (
    <div className="max-w-6xl mx-auto">
      <motion.div initial={{ opacity: 0, y: -10 }} animate={{ opacity: 1, y: 0 }} className="mb-6">
        <h1 className="text-2xl font-bold text-white flex items-center gap-2">
          <Zap size={22} className="text-yellow-400" />
          AI Insight
        </h1>
        <p className="text-gray-400 text-sm mt-1">AI-powered infrastructure analytics and predictions</p>
      </motion.div>

      {/* Insights */}
      <div className="grid grid-cols-1 md:grid-cols-2 gap-4 mb-6">
        {insights.length === 0 ? (
          <motion.div initial={{ opacity: 0, y: 20 }} animate={{ opacity: 1, y: 0 }} className="col-span-full text-center py-12 bg-gray-900/80 backdrop-blur border border-gray-800/50 rounded-2xl">
            <p className="text-gray-500 text-sm">AI insights available when infrastructure is connected.</p>
          </motion.div>
        ) : (
          insights.map((insight, i) => (
            <motion.div
              key={i}
              initial={{ opacity: 0, y: 20 }}
              animate={{ opacity: 1, y: 0 }}
              transition={{ delay: i * 0.1 }}
              whileHover={{ y: -2 }}
              className="bg-gray-900/80 backdrop-blur border border-gray-800/50 rounded-2xl p-5"
            >
              <div className="flex items-start gap-4">
                <div className={`w-10 h-10 rounded-xl ${insight.bg} flex items-center justify-center shrink-0`}>
                  <insight.icon size={20} className={insight.color} />
                </div>
                <div className="flex-1 min-w-0">
                  <h3 className="text-white font-medium text-sm">{insight.title}</h3>
                  <p className="text-gray-400 text-xs mt-1">{insight.description}</p>
                  <div className="mt-3 space-y-1">
                    {insight.details.map((d: string, j: number) => (
                      <div key={j} className="text-xs text-gray-500 flex items-center gap-1.5">
                        <div className="w-1 h-1 rounded-full bg-gray-600" />
                        {d}
                      </div>
                    ))}
                  </div>
                </div>
              </div>
            </motion.div>
          ))
        )}
      </div>

      {/* Predictions */}
      <motion.div
        initial={{ opacity: 0, y: 20 }}
        animate={{ opacity: 1, y: 0 }}
        transition={{ delay: 0.5 }}
        className="bg-gray-900/80 backdrop-blur border border-gray-800/50 rounded-2xl p-5 mb-6"
      >
        <h2 className="text-white font-medium text-sm mb-4 flex items-center gap-2">
          <TrendingUp size={16} className="text-blue-400" />
          AI Predictions & Risk Assessment
        </h2>
        {predictions.length === 0 ? (
          <p className="text-gray-500 text-sm text-center py-6">AI insights available when infrastructure is connected.</p>
        ) : (
          <div className="grid grid-cols-2 md:grid-cols-4 gap-4">
            {predictions.map((p, i) => (
              <motion.div
                key={i}
                initial={{ opacity: 0 }}
                animate={{ opacity: 1 }}
                transition={{ delay: 0.6 + i * 0.1 }}
                className="bg-gray-800/50 rounded-xl p-4"
              >
                <div className="flex items-center gap-2 mb-2">
                  <p.icon size={14} className="text-gray-500" />
                  <span className="text-gray-400 text-[11px]">{p.label}</span>
                </div>
                <div className={`text-lg font-bold ${p.color}`}>{p.value}</div>
                <div className="text-gray-600 text-[10px] mt-1">{p.detail}</div>
              </motion.div>
            ))}
          </div>
        )}
      </motion.div>

      {/* Trends */}
      <motion.div
        initial={{ opacity: 0, y: 20 }}
        animate={{ opacity: 1, y: 0 }}
        transition={{ delay: 0.7 }}
        className="bg-gray-900/80 backdrop-blur border border-gray-800/50 rounded-2xl p-5"
      >
        <h2 className="text-white font-medium text-sm mb-4 flex items-center gap-2">
          <BarChart3 size={16} className="text-purple-400" />
          Metric Trends (7-Day)
        </h2>
        {trends.length === 0 ? (
          <p className="text-gray-500 text-sm text-center py-6">No trend data available.</p>
        ) : (
          <div className="space-y-2">
            {trends.map((t, i) => (
              <motion.div
                key={i}
                initial={{ opacity: 0, x: -10 }}
                animate={{ opacity: 1, x: 0 }}
                transition={{ delay: 0.8 + i * 0.05 }}
                className="flex items-center justify-between p-3 bg-gray-800/30 rounded-xl"
              >
                <span className="text-gray-400 text-xs">{t.metric}</span>
                <div className="flex items-center gap-4">
                  <span className="text-gray-300 text-xs font-medium">{t.current}</span>
                  <div className={`flex items-center gap-1 text-xs ${t.good ? (t.change < 0 ? 'text-green-400' : 'text-green-400') : 'text-red-400'}`}>
                    {t.change > 0 ? <ArrowUp size={10} /> : <ArrowDown size={10} />}
                    {Math.abs(t.change)}%
                  </div>
                </div>
              </motion.div>
            ))}
          </div>
        )}
      </motion.div>
    </div>
  )
}
