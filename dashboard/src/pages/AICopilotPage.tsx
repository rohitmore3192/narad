import { useState, useRef, useEffect } from 'react'
import { useQuery } from '@tanstack/react-query'
import {
  Send, Bot, User, Sparkles, RefreshCw, AlertTriangle,
  ChevronRight, Activity, Shield
} from 'lucide-react'

const BASE = 'http://localhost:9099/api/v2/ai'

async function fetchJSON(path: string, opts?: RequestInit) {
  const token = localStorage.getItem('narad_token')
  const headers: Record<string, string> = { 'Content-Type': 'application/json' }
  if (token) headers['Authorization'] = `Bearer ${token}`
  const res = await fetch(`${BASE}${path}`, { headers, ...opts })
  return res.json()
}

interface Message {
  role: 'user' | 'assistant'
  content: string
  timestamp: Date
  findings?: any[]
  recommendations?: string[]
  agents?: string[]
}

const suggestedPrompts = [
  'Why are there any slow servers?',
  'Show security risks',
  'Which applications depend on PostgreSQL?',
  'Show unhealthy PM2 processes',
  'Which SSL certificates expire next week?',
  'What servers have low disk space?',
  'Can I deploy another application?',
  'Recommend infrastructure optimizations',
  'Show configuration drift',
  'Predict next month CPU usage',
]

export function AICopilotPage() {
  const [messages, setMessages] = useState<Message[]>([{
    role: 'assistant',
    content: "Hello! I'm your Infrastructure Copilot. I can analyze servers, diagnose issues, find security risks, predict resource trends, and recommend optimizations. How can I help you today?",
    timestamp: new Date(),
  }])
  const [input, setInput] = useState('')
  const [loading, setLoading] = useState(false)
  const chatEndRef = useRef<HTMLDivElement>(null)
  const inputRef = useRef<HTMLInputElement>(null)

  const { data: agentsData } = useQuery({
    queryKey: ['ai-agents'],
    queryFn: () => fetchJSON('/agents'),
    refetchInterval: 60000,
  })

  const { data: insightsData } = useQuery({
    queryKey: ['ai-insights'],
    queryFn: () => fetchJSON('/insights'),
    refetchInterval: 30000,
  })

  useEffect(() => {
    chatEndRef.current?.scrollIntoView({ behavior: 'smooth' })
  }, [messages])

  const send = async (query: string) => {
    if (!query.trim() || loading) return
    setInput('')
    setLoading(true)

    const userMsg: Message = { role: 'user', content: query, timestamp: new Date() }
    setMessages(prev => [...prev, userMsg])

    try {
      const data = await fetchJSON('/chat', {
        method: 'POST',
        body: JSON.stringify({ query, safety_level: 'recommend' }),
      })

      const resp = data.data || data
      const aiMsg: Message = {
        role: 'assistant',
        content: resp.content || 'No response generated.',
        timestamp: new Date(),
        findings: resp.findings,
        recommendations: resp.recommendations,
        agents: resp.agents_used,
      }
      setMessages(prev => [...prev, aiMsg])
    } catch {
      setMessages(prev => [...prev, { role: 'assistant', content: 'Failed to get AI response. The backend may not be running.', timestamp: new Date() }])
    }
    setLoading(false)
  }

  const handleKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault()
      send(input)
    }
  }

  const agents = agentsData?.data || []
  const insights = insightsData?.data?.insights || []

  return (
    <div className="flex h-full">
      {/* Main chat area */}
      <div className="flex-1 flex flex-col">
        <div className="flex items-center justify-between px-6 py-4 border-b border-white/5">
          <div>
            <h1 className="text-lg font-bold text-white flex items-center gap-2">
              <Sparkles size={20} className="text-purple-400" /> AI Copilot
            </h1>
            <p className="text-xs text-gray-500">{agents.length} specialized agents available</p>
          </div>
          <div className="flex items-center gap-2 text-xs text-gray-500">
            <Activity size={12} className={loading ? 'text-green-400 animate-pulse' : 'text-gray-600'} />
            {loading ? 'Thinking...' : 'Ready'}
          </div>
        </div>

        {/* Messages */}
        <div className="flex-1 overflow-y-auto px-6 py-4 space-y-4">
          {messages.map((msg, i) => (
            <div key={i} className={`flex gap-3 ${msg.role === 'user' ? 'flex-row-reverse' : ''}`}>
              <div className={`w-8 h-8 rounded-lg flex items-center justify-center shrink-0 ${
                msg.role === 'user' ? 'bg-blue-600' : 'bg-purple-600'
              }`}>
                {msg.role === 'user' ? <User size={14} className="text-white" /> : <Bot size={14} className="text-white" />}
              </div>
              <div className={`max-w-[75%] rounded-2xl px-4 py-3 ${
                msg.role === 'user' ? 'bg-blue-600 text-white' : 'glass border border-white/5 text-gray-200'
              }`}>
                <div className="text-sm whitespace-pre-wrap">{msg.content}</div>

                {msg.agents && msg.agents.length > 0 && (
                  <div className="flex gap-1 mt-2 flex-wrap">
                    {msg.agents.map(a => (
                      <span key={a} className="text-[10px] px-1.5 py-0.5 rounded bg-purple-500/20 text-purple-400">{a}</span>
                    ))}
                  </div>
                )}

                {msg.recommendations && msg.recommendations.length > 0 && (
                  <div className="mt-2 border-t border-white/10 pt-2">
                    <div className="text-xs text-gray-400 font-medium mb-1">Recommendations:</div>
                    {msg.recommendations.map((r, j) => (
                      <div key={j} className="flex items-start gap-1 text-xs text-gray-400">
                        <ChevronRight size={12} className="mt-0.5 shrink-0 text-green-400" />
                        <span>{r}</span>
                      </div>
                    ))}
                  </div>
                )}
              </div>
            </div>
          ))}

          {loading && (
            <div className="flex gap-3">
              <div className="w-8 h-8 rounded-lg bg-purple-600 flex items-center justify-center"><Bot size={14} className="text-white" /></div>
              <div className="glass border border-white/5 rounded-2xl px-4 py-3 text-sm text-gray-400">
                <RefreshCw size={14} className="animate-spin inline mr-2" /> Analyzing infrastructure...
              </div>
            </div>
          )}

          <div ref={chatEndRef} />
        </div>

        {/* Suggested prompts */}
        {messages.length <= 1 && (
          <div className="px-6 pb-2">
            <div className="flex gap-2 flex-wrap">
              {suggestedPrompts.slice(0, 6).map(p => (
                <button key={p} onClick={() => send(p)}
                  className="text-xs px-3 py-1.5 rounded-full glass border border-white/5 text-gray-400 hover:text-white hover:border-white/10 transition-all">
                  {p}
                </button>
              ))}
            </div>
          </div>
        )}

        {/* Input */}
        <div className="px-6 py-4 border-t border-white/5">
          <div className="flex gap-2">
            <input ref={inputRef} type="text" value={input} onChange={e => setInput(e.target.value)}
              onKeyDown={handleKeyDown} placeholder="Ask about your infrastructure..."
              className="flex-1 bg-gray-800 border border-gray-700 rounded-xl px-4 py-2.5 text-gray-200 text-sm focus:outline-none focus:border-purple-500"
              disabled={loading} />
            <button onClick={() => send(input)} disabled={loading || !input.trim()}
              className="px-4 py-2.5 bg-purple-600 hover:bg-purple-700 disabled:opacity-50 text-white rounded-xl transition-colors">
              <Send size={16} />
            </button>
          </div>
        </div>
      </div>

      {/* Right sidebar — insights + agents */}
      <div className="w-80 border-l border-white/5 p-4 space-y-4 overflow-y-auto hidden xl:block">
        {/* Insights */}
        <div>
          <h3 className="text-xs font-medium text-gray-400 uppercase tracking-wider mb-2 flex items-center gap-1.5">
            <AlertTriangle size={12} /> Insights
          </h3>
          {insights.length === 0 ? (
            <p className="text-xs text-gray-600">No active insights</p>
          ) : (
            <div className="space-y-1.5">
              {insights.slice(0, 8).map((ins: any, i: number) => (
                <div key={i} className={`text-xs p-2 rounded-lg ${
                  ins.severity === 'critical' ? 'bg-red-500/10 border border-red-500/20 text-red-400' :
                  ins.severity === 'high' ? 'bg-orange-500/10 border border-orange-500/20 text-orange-400' :
                  'bg-yellow-500/10 border border-yellow-500/20 text-yellow-400'
                }`}>
                  {ins.title}
                </div>
              ))}
            </div>
          )}
        </div>

        {/* Agents */}
        <div>
          <h3 className="text-xs font-medium text-gray-400 uppercase tracking-wider mb-2 flex items-center gap-1.5">
            <Shield size={12} /> Specialized Agents
          </h3>
          <div className="space-y-1 max-h-80 overflow-y-auto">
            {agents.slice(0, 15).map((a: any) => (
              <div key={a.name} className="flex items-center gap-2 text-xs py-1.5 border-b border-white/5 last:border-0">
                <div className="w-1.5 h-1.5 rounded-full bg-green-500" />
                <div>
                  <div className="text-gray-300 font-medium">{a.name}</div>
                  <div className="text-gray-600">{a.role}</div>
                </div>
              </div>
            ))}
          </div>
        </div>
      </div>
    </div>
  )
}
