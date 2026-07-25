import { useState, useEffect } from 'react'
import { Link, useLocation, useNavigate } from 'react-router-dom'
import { motion, AnimatePresence } from 'framer-motion'
import {
  LayoutDashboard, Server, Link2, Building2, Users, Activity,
  BellRing, ScrollText, SearchCheck, Settings, BookOpen,
  BrainCircuit, GitFork, Home, Sparkles, TrendingUp, Search,
  Layers, Brain, Bug, Tag, Box, ShoppingBag, Layout, GitBranch, Zap, Shield,
  Wrench, Download, Terminal,
  HelpCircle, MessageCircle,
  Bell, Sun, Moon, ChevronLeft, LogOut,
} from 'lucide-react'
import { useAuth } from '../../auth/AuthContext'
import { CommandPalette } from '../CommandPalette'
import { HelpSidebar } from '../HelpSidebar'


export function AppShell({ children }: { children: React.ReactNode }) {
  const [collapsed, setCollapsed] = useState(false)
  const [dark, setDark] = useState(() => {
    try { return localStorage.getItem('narad_theme') !== 'light' } catch { return true }
  })

  useEffect(() => {
    document.documentElement.classList.toggle('light', !dark)
    localStorage.setItem('narad_theme', dark ? 'dark' : 'light')
  }, [dark])
  const [helpOpen, setHelpOpen] = useState(false)
  const { pathname } = useLocation()
  const navigate = useNavigate()
  const { user, logout } = useAuth()

  const navItems = [
    { to: '/', icon: Home, label: 'Home' },
    { to: '/dashboard', icon: LayoutDashboard, label: 'Dashboard' },
    { to: '/ai', icon: BrainCircuit, label: 'AI Command' },
    { to: '/ai-copilot', icon: Sparkles, label: 'AI Copilot' },
    { to: '/ai-ask', icon: Sparkles, label: 'AI Ask' },
    { to: '/ai-insight', icon: TrendingUp, label: 'AI Insight' },
    { to: '/ai-search', icon: Search, label: 'AI Search' },
    { to: '/topology', icon: GitFork, label: 'Topology' },
    { to: '/operations', icon: Activity, label: 'Operations' },
    { to: '/servers', icon: Server, label: 'Servers' },
    { to: '/pm2', icon: Box, label: 'PM2 Manager' },
    { to: '/connections', icon: Link2, label: 'Connections' },
    { to: '/organizations', icon: Building2, label: 'Organizations' },
    { to: '/users', icon: Users, label: 'Users' },
    { to: '/alerts', icon: BellRing, label: 'Alerts' },
    { to: '/logs', icon: ScrollText, label: 'Logs' },
    { to: '/rca', icon: SearchCheck, label: 'RCA' },
    { to: '/docs', icon: BookOpen, label: 'Documentation' },
    ...(user?.role === 'super_admin' ? [
      { to: '/kb-dashboard', icon: Layers, label: 'KB Dashboard' },
      { to: '/knowledge-base', icon: BookOpen, label: 'KB Browser' },
      { to: '/architecture', icon: Brain, label: 'Architecture' },
      { to: '/agent-explorer', icon: BrainCircuit, label: 'AI Agents' },
      { to: '/faq', icon: MessageCircle, label: 'FAQ' },
      { to: '/terminology', icon: Tag, label: 'Terminology' },
      { to: '/troubleshooting', icon: Bug, label: 'Troubleshoot' },
    ] : []),
    { to: '/settings', icon: Settings, label: 'Settings' },
    { to: '/marketplace', icon: ShoppingBag, label: 'Marketplace' },
    { to: '/blueprints', icon: Layout, label: 'Blueprints' },
    { to: '/knowledge-graph', icon: GitBranch, label: 'Knowledge Graph' },
    { to: '/automation', icon: Zap, label: 'Automation' },
    { to: '/guardian', icon: Shield, label: 'Guardian' },
    { to: '/diagnostics', icon: Activity, label: 'Diagnostics' },
    { to: '/setup', icon: Download, label: 'Install Agent' },
    { to: '/command-center', icon: Terminal, label: 'Command Center' },
    { to: '/exec-cc', icon: Wrench, label: 'Exec Dashboard' },
  ]

  return (
    <div className={dark ? '' : 'light'}>
      <div className="flex h-screen" style={{ background: dark ? '#0B1220' : '#f8fafc' }}>
        <CommandPalette />
        <AnimatePresence>{helpOpen && <HelpSidebar onClose={() => setHelpOpen(false)} />}</AnimatePresence>
        <motion.aside animate={{ width: collapsed ? 64 : 240 }} transition={{ duration: 0.3, ease: [0.16,1,0.3,1] }}
          className="glass border-r border-white/5 flex flex-col shrink-0 overflow-hidden relative">
          <div className="flex items-center h-14 px-3 border-b border-white/5 shrink-0">
            <div className="w-8 h-8 rounded-lg bg-gradient-to-br from-blue-600 to-purple-600 flex items-center justify-center shrink-0"><span className="text-white font-bold text-xs">N</span></div>
            {!collapsed && <span className="text-white font-semibold text-sm ml-2 truncate">Narad</span>}
          </div>
          <nav className="flex-1 overflow-y-auto p-2 space-y-0.5">
            {navItems.map(item => {
              const active = pathname === item.to
              return (
                <motion.div key={item.to} whileHover={{ x: 2 }} whileTap={{ scale: 0.98 }}>
                  <Link to={item.to}
                    className={`flex items-center gap-3 px-3 py-2.5 rounded-xl text-sm transition-all group ${active ? 'bg-gradient-to-r from-blue-500/10 to-purple-500/10 text-blue-400 font-medium' : 'text-gray-400 hover:text-gray-200 hover:bg-gray-800/50'}`}
                    title={collapsed ? item.label : undefined}>
                    <item.icon size={20} className={active ? 'text-blue-400' : ''} />
                    {!collapsed && <span className="truncate">{item.label}</span>}
                    {active && <motion.div layoutId="activeNav" className="absolute left-0 top-1/2 -translate-y-1/2 w-0.5 h-6 bg-gradient-to-b from-blue-500 to-purple-500 rounded-full" />}
                  </Link>
                </motion.div>
              )
            })}
          </nav>
          <div className="p-3 border-t border-white/5 shrink-0">
            <div className="flex items-center gap-2">
              <div className="w-7 h-7 rounded-full bg-gradient-to-br from-blue-500 to-purple-600 flex items-center justify-center text-white text-[10px] font-bold shrink-0">{user?.username?.charAt(0)}</div>
              {!collapsed && <div className="flex-1 min-w-0"><div className="text-white text-xs truncate">{user?.username}</div><div className="text-gray-500 text-[10px] capitalize">{user?.role?.replace('_',' ')}</div></div>}
              {!collapsed && <button onClick={() => { logout(); navigate('/login') }} className="text-gray-500 hover:text-red-400"><LogOut size={14} /></button>}
            </div>
          </div>
          <button onClick={() => setCollapsed(!collapsed)} className="absolute -right-3 top-1/2 -translate-y-1/2 w-6 h-6 rounded-full bg-gray-600 border border-gray-500 flex items-center justify-center text-gray-300 hover:text-white hover:bg-gray-500 transition-all">
            <ChevronLeft size={12} style={{ transform: collapsed ? 'rotate(180deg)' : 'rotate(0deg)' }} />
          </button>
        </motion.aside>
        <div className="flex-1 flex flex-col min-w-0">
          <header className="h-14 glass border-b border-white/5 flex items-center justify-between px-4 shrink-0">
            <button onClick={() => navigate('/')} className="text-xs text-gray-500 hover:text-gray-300 flex items-center gap-1"><Home size={12} />Home</button>
            <div className="flex items-center gap-2">
              <button className="p-2 rounded-lg hover:bg-white/5 text-gray-400 relative"><Bell size={16} /><span className="absolute top-1.5 right-1.5 w-1.5 h-1.5 bg-red-500 rounded-full" /></button>
              <button onClick={() => setHelpOpen(!helpOpen)} className="p-2 rounded-lg hover:bg-white/5 text-gray-400"><HelpCircle size={16} /></button>
              <button onClick={() => setDark(!dark)} className="p-2 rounded-lg hover:bg-white/5 text-gray-400">{dark ? <Sun size={16} /> : <Moon size={16} />}</button>
            </div>
          </header>
          <motion.main key={pathname} initial={{ opacity: 0, y: 6 }} animate={{ opacity: 1, y: 0 }} transition={{ duration: 0.2 }} className="flex-1 overflow-y-auto p-6">{children}</motion.main>
        </div>
      </div>
    </div>
  )
}
