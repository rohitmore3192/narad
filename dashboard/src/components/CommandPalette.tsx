import { useState, useEffect, useRef } from 'react'
import { motion, AnimatePresence } from 'framer-motion'
import { Search, Zap, FileText, BookOpen, Settings, Server, AlertTriangle, ArrowRight, Command } from 'lucide-react'
import { useNavigate } from 'react-router-dom'

interface CommandItem {
  id: string; label: string; description: string; icon: any; action: () => void; category: string
}

export function CommandPalette() {
  const [open, setOpen] = useState(false)
  const [query, setQuery] = useState('')
  const [selectedIdx, setSelectedIdx] = useState(0)
  const navigate = useNavigate()
  const inputRef = useRef<HTMLInputElement>(null)

  const allCommands: CommandItem[] = [
    { id: 'dashboard', label: 'Dashboard', description: 'System overview and health metrics', icon: Zap, action: () => navigate('/dashboard'), category: 'Navigation' },
    { id: 'servers', label: 'Servers', description: 'Server registry and management', icon: Server, action: () => navigate('/servers'), category: 'Navigation' },
    { id: 'connections', label: 'Connections', description: 'Connection manager', icon: Server, action: () => navigate('/connections'), category: 'Navigation' },
    { id: 'alerts', label: 'Alerts', description: 'Active alerts and rules', icon: AlertTriangle, action: () => navigate('/alerts'), category: 'Navigation' },
    { id: 'kb', label: 'Knowledge Base', description: 'Documentation and guides', icon: BookOpen, action: () => navigate('/knowledge-base'), category: 'Navigation' },
    { id: 'settings', label: 'Settings', description: 'Platform configuration', icon: Settings, action: () => navigate('/settings'), category: 'Navigation' },
    { id: 'ai-ask', label: 'Ask AI', description: 'Chat with Narad AI assistant', icon: Zap, action: () => navigate('/ai-ask'), category: 'AI Tools' },
    { id: 'ai-insight', label: 'AI Insights', description: 'Infrastructure analytics', icon: Zap, action: () => navigate('/ai-insight'), category: 'AI Tools' },
    { id: 'ai-search', label: 'AI Search', description: 'Semantic knowledge search', icon: Search, action: () => navigate('/ai-search'), category: 'AI Tools' },
    { id: 'faq', label: 'FAQ', description: 'Frequently asked questions', icon: FileText, action: () => navigate('/faq'), category: 'Help' },
    { id: 'terms', label: 'Terminology', description: 'Technical term dictionary', icon: BookOpen, action: () => navigate('/terminology'), category: 'Help' },
    { id: 'troubleshoot', label: 'Troubleshooting', description: 'Error resolution guides', icon: AlertTriangle, action: () => navigate('/troubleshooting'), category: 'Help' },
    { id: 'home', label: 'Home', description: 'Narad Engine home', icon: Zap, action: () => navigate('/'), category: 'Navigation' },
  ]

  const filtered = query
    ? allCommands.filter(c => c.label.toLowerCase().includes(query.toLowerCase()) || c.description.toLowerCase().includes(query.toLowerCase()))
    : allCommands

  useEffect(() => {
    const handler = (e: KeyboardEvent) => {
      if ((e.ctrlKey || e.metaKey) && e.key === 'k') { e.preventDefault(); setOpen(prev => !prev) }
      if (e.key === 'F1') { e.preventDefault(); navigate('/knowledge-base') }
      if (e.key === 'Escape' && open) { setOpen(false) }
    }
    window.addEventListener('keydown', handler)
    return () => window.removeEventListener('keydown', handler)
  }, [open, navigate])

  useEffect(() => { if (open) inputRef.current?.focus(); setQuery(''); setSelectedIdx(0) }, [open])

  const handleKey = (e: React.KeyboardEvent) => {
    if (e.key === 'ArrowDown') { e.preventDefault(); setSelectedIdx(i => Math.min(i + 1, filtered.length - 1)) }
    if (e.key === 'ArrowUp') { e.preventDefault(); setSelectedIdx(i => Math.max(i - 1, 0)) }
    if (e.key === 'Enter' && filtered[selectedIdx]) { filtered[selectedIdx].action(); setOpen(false) }
  }

  return (
    <AnimatePresence>
      {open && (
        <>
          <motion.div initial={{ opacity: 0 }} animate={{ opacity: 1 }} exit={{ opacity: 0 }} className="fixed inset-0 bg-black/60 backdrop-blur-sm z-50" onClick={() => setOpen(false)} />
          <motion.div initial={{ opacity: 0, scale: 0.95, y: -20 }} animate={{ opacity: 1, scale: 1, y: 0 }} exit={{ opacity: 0, scale: 0.95, y: -20 }} transition={{ duration: 0.15 }} className="fixed top-[20%] left-1/2 -translate-x-1/2 w-full max-w-lg z-50">
            <div className="bg-gray-900 border border-gray-700 rounded-2xl shadow-2xl overflow-hidden">
              <div className="flex items-center gap-3 px-4 py-3 border-b border-gray-800">
                <Search size={16} className="text-gray-500" />
                <input ref={inputRef} value={query} onChange={e => { setQuery(e.target.value); setSelectedIdx(0) }} onKeyDown={handleKey} placeholder="Search pages, docs, settings, AI tools..." className="flex-1 bg-transparent text-white text-sm outline-none placeholder-gray-500" />
                <kbd className="px-2 py-0.5 text-[10px] text-gray-500 bg-gray-800 rounded border border-gray-700">ESC</kbd>
              </div>
              <div className="max-h-64 overflow-y-auto p-2">
                {filtered.map((item, i) => (
                  <motion.button key={item.id} initial={{ opacity: 0 }} animate={{ opacity: 1 }} transition={{ delay: i * 0.01 }} onClick={() => { item.action(); setOpen(false) }} className={`flex items-center gap-3 w-full text-left px-3 py-2.5 rounded-lg text-sm transition-all ${i === selectedIdx ? 'bg-blue-500/10 text-blue-400' : 'text-gray-300 hover:bg-gray-800'}`}>
                    <item.icon size={16} className={i === selectedIdx ? 'text-blue-400' : 'text-gray-500'} />
                    <div className="flex-1">
                      <div className="font-medium">{item.label}</div>
                      <div className="text-xs text-gray-500">{item.description}</div>
                    </div>
                    <span className="text-[10px] text-gray-600">{item.category}</span>
                    {i === selectedIdx && <ArrowRight size={14} className="text-blue-400" />}
                  </motion.button>
                ))}
                {filtered.length === 0 && <div className="text-center py-8 text-gray-500 text-sm">No results for "{query}"</div>}
              </div>
              <div className="px-4 py-2 border-t border-gray-800 flex items-center justify-between text-[10px] text-gray-600">
                <span><kbd className="px-1 py-0.5 bg-gray-800 rounded">↑↓</kbd> Navigate  <kbd className="px-1 py-0.5 bg-gray-800 rounded ml-1">Enter</kbd> Open  <kbd className="px-1 py-0.5 bg-gray-800 rounded ml-1">Ctrl+K</kbd> Toggle</span>
                <span className="flex items-center gap-1"><Command size={10} /> Command Palette</span>
              </div>
            </div>
          </motion.div>
        </>
      )}
    </AnimatePresence>
  )
}
