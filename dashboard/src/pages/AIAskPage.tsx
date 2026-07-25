import { useState, useRef, useEffect } from 'react'
import { motion, AnimatePresence } from 'framer-motion'
import { Send, Bot, User, Sparkles, Loader2, Shield, Server, ExternalLink, BrainCircuit, FileText, Network, Code, Key, Zap } from 'lucide-react'
import ReactMarkdown from 'react-markdown'
import { askAI } from '../api/ai'

interface Message {
  role: 'user' | 'assistant'
  content: string
  timestamp: Date
  summary?: string
  followUps?: string[]
  relatedDocs?: { title: string; path: string }[]
  bullets?: string[]
}

const suggestedQuestions = [
  { icon: Server, text: 'How many servers are online?' },
  { icon: Shield, text: 'Show me the current security posture' },
  { icon: Network, text: 'Explain the tunnel protocol architecture' },
  { icon: BrainCircuit, text: 'What AI agents does Narad have?' },
  { icon: Code, text: 'How do I integrate via the API?' },
  { icon: Key, text: 'How does authentication work?' },
  { icon: Zap, text: 'What are the recommended deployment practices?' },
  { icon: FileText, text: 'Show me the latest release notes' },
]

export function AIAskPage() {
  const [messages, setMessages] = useState<Message[]>([{
    role: 'assistant', content: 'Hello! I\'m Narad AI, powered by the Narad Knowledge Base. Ask me anything about infrastructure, architecture, security, APIs, deployment, or troubleshooting.', timestamp: new Date(),
    followUps: ['How many servers are online?', 'Explain the architecture', 'What security features exist?', 'How do I deploy Narad?'],
  }])
  const [input, setInput] = useState('')
  const [loading, setLoading] = useState(false)
  const endRef = useRef<HTMLDivElement>(null)

  useEffect(() => { endRef.current?.scrollIntoView({ behavior: 'smooth' }) }, [messages])

  const handleAsk = async (question?: string) => {
    const q = question || input.trim()
    if (!q || loading) return

    const userMsg: Message = { role: 'user', content: q, timestamp: new Date() }
    setMessages(prev => [...prev, userMsg])
    setInput('')
    setLoading(true)

    try {
      const res = await askAI(q, undefined, 'infrastructure')
      const respText = res.data?.response || ''
      setMessages(prev => [...prev, { role: 'assistant', content: respText, timestamp: new Date() }])
    } catch {
      setMessages(prev => [...prev, {
        role: 'assistant', content: 'AI service unavailable. Check backend connection.',
        timestamp: new Date(),
      }])
    }
    setLoading(false)
  }

  return (
    <div className="flex flex-col h-[calc(100vh-6rem)] max-w-4xl mx-auto" style={{ background: '#fff', borderRadius: 16 }}>
      <motion.div initial={{ opacity: 0, y: -10 }} animate={{ opacity: 1, y: 0 }} className="mb-4">
        <h1 className="text-2xl font-bold text-gray-900 flex items-center gap-2">
          <Sparkles size={22} className="text-purple-600" />Ask Narad AI
        </h1>
        <p className="text-gray-500 text-sm mt-1">Product Knowledge Assistant — answers from official documentation</p>
      </motion.div>

      <div className="flex-1 overflow-y-auto space-y-4 mb-4 pr-2">
        <AnimatePresence>
          {messages.map((msg, i) => (
            <motion.div key={i} initial={{ opacity: 0, y: 10 }} animate={{ opacity: 1, y: 0 }} className={`flex gap-3 ${msg.role === 'user' ? 'flex-row-reverse' : ''}`}>
              <div className={`w-8 h-8 rounded-lg flex items-center justify-center shrink-0 ${msg.role === 'assistant' ? 'bg-gradient-to-br from-purple-600 to-blue-600' : 'bg-gray-200'}`}>
                {msg.role === 'assistant' ? <Bot size={16} className="text-white" /> : <User size={16} className="text-gray-500" />}
              </div>
              <div className={`max-w-[82%] rounded-2xl px-4 py-3 ${msg.role === 'user' ? 'bg-blue-600 text-white' : 'bg-gray-50 border border-gray-100'}`}>
                {msg.summary && <div className="text-xs font-semibold text-purple-600 mb-2 pb-2 border-b border-gray-200">Executive Summary: {msg.summary}</div>}
                <div className={`text-sm whitespace-pre-wrap leading-relaxed ${msg.role === 'user' ? 'text-white' : 'text-gray-700'}`}>
                  <ReactMarkdown>{msg.content}</ReactMarkdown>
                </div>
                {msg.followUps && i === messages.length - 1 && (
                  <div className="mt-4 pt-3 border-t border-gray-200">
                    <div className="text-xs text-gray-400 mb-2">Follow-up Questions</div>
                    <div className="flex flex-wrap gap-2">
                      {msg.followUps.map(f => (
                        <button key={f} onClick={() => handleAsk(f)} className="px-3 py-1.5 bg-purple-50 text-purple-700 rounded-lg text-xs hover:bg-purple-100 transition-colors">{f}</button>
                      ))}
                    </div>
                  </div>
                )}
                {msg.relatedDocs && i === messages.length - 1 && (
                  <div className="mt-3 pt-3 border-t border-gray-200">
                    <div className="text-xs text-gray-400 mb-2">Related Documentation</div>
                    {msg.relatedDocs.map(d => (
                      <a key={d.path} href={`/knowledge-base?file=${d.path}`} className="flex items-center gap-1 text-blue-600 text-xs hover:underline py-0.5"><ExternalLink size={10} />{d.title}</a>
                    ))}
                  </div>
                )}
                <div className="text-[10px] text-gray-400 mt-1.5">{msg.timestamp.toLocaleTimeString()}</div>
              </div>
            </motion.div>
          ))}
        </AnimatePresence>
        {loading && (
          <motion.div initial={{ opacity: 0 }} animate={{ opacity: 1 }} className="flex gap-3">
            <div className="w-8 h-8 rounded-lg bg-gradient-to-br from-purple-600 to-blue-600 flex items-center justify-center"><Loader2 size={16} className="text-white animate-spin" /></div>
            <div className="bg-gray-50 border border-gray-100 rounded-2xl px-4 py-3 text-sm text-gray-400">Searching Knowledge Base...</div>
          </motion.div>
        )}
        <div ref={endRef} />
      </div>

      {messages.length === 1 && (
        <div className="mb-4">
          <div className="text-xs text-gray-400 mb-2">Suggested Questions</div>
          <div className="grid grid-cols-2 gap-2">
            {suggestedQuestions.map(s => (
              <button key={s.text} onClick={() => handleAsk(s.text)} className="flex items-center gap-2 p-3 bg-gray-50 border border-gray-100 rounded-xl text-left text-sm text-gray-600 hover:bg-gray-100 hover:border-purple-200 transition-all group">
                <s.icon size={16} className="text-gray-400 group-hover:text-purple-500 transition-colors" />{s.text}
              </button>
            ))}
          </div>
        </div>
      )}

      <div className="flex gap-2 border-t border-gray-100 pt-3">
        <div className="relative flex-1">
          <input value={input} onChange={e => setInput(e.target.value)} onKeyDown={e => e.key === 'Enter' && !e.shiftKey && handleAsk()} placeholder="Ask anything about Narad Engine..." className="w-full pl-4 pr-12 py-3 bg-gray-50 border border-gray-200 rounded-xl text-sm text-gray-900 placeholder-gray-400 focus:outline-none focus:border-purple-400 focus:ring-1 focus:ring-purple-400" />
          <button className="absolute right-2 top-1/2 -translate-y-1/2 p-1.5 text-gray-400 hover:text-purple-500"><Sparkles size={16} /></button>
        </div>
        <button onClick={() => handleAsk()} disabled={loading || !input.trim()} className="px-6 py-3 bg-gradient-to-r from-purple-600 to-blue-600 text-white rounded-xl text-sm font-semibold hover:shadow-lg disabled:opacity-40 transition-all flex items-center gap-2">
          {loading ? <Loader2 size={16} className="animate-spin" /> : <Send size={16} />}Ask
        </button>
      </div>
    </div>
  )
}
