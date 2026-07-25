import { useState, useEffect, useCallback } from 'react'
import { motion, AnimatePresence } from 'framer-motion'

const fadeUp = { hidden: { opacity: 0, y: 30 }, visible: (i: number) => ({ opacity: 1, y: 0, transition: { delay: i * 0.1, duration: 0.6, ease: [0.16, 1, 0.3, 1] } }) }
const fadeScale = { hidden: { opacity: 0, scale: 0.95 }, visible: { opacity: 1, scale: 1, transition: { duration: 0.5, ease: [0.16, 1, 0.3, 1] } } }
const cardHover = { whileHover: { y: -4, transition: { duration: 0.2 } }, whileTap: { scale: 0.98 } }

type Theme = 'dark' | 'light'

export default function App() {
  const [theme, setTheme] = useState<Theme>(() => (localStorage.getItem('narad-theme') as Theme) || 'dark')
  const [tab, setTab] = useState<'linux' | 'windows'>('linux')

  useEffect(() => {
    document.documentElement.className = theme
    localStorage.setItem('narad-theme', theme)
  }, [theme])

  const toggleTheme = () => setTheme(t => t === 'dark' ? 'light' : 'dark')
  const copyCode = (text: string) => { navigator.clipboard.writeText(text) }

  return (
    <div className={`min-h-screen transition-colors duration-300 ${theme === 'dark' ? 'bg-[#0B1220] text-[#F1F5F9]' : 'bg-[#F8FAFC] text-[#0F172A]'}`}>
      {/* Nav */}
      <nav className={`fixed top-0 inset-x-0 z-50 backdrop-blur-xl border-b transition-all duration-300 ${theme === 'dark' ? 'bg-[#0B1220]/85 border-white/5' : 'bg-white/85 border-black/5'}`}>
        <div className="max-w-6xl mx-auto px-8 h-16 flex items-center justify-between">
          <a href="/" className="flex items-center gap-2.5 font-bold text-lg text-inherit no-underline">
            <div className="w-8 h-8 rounded-lg bg-gradient-to-br from-blue-500 to-purple-600 flex items-center justify-center text-white font-extrabold text-xs">N</div>
            Narad Engine
          </a>
          <div className="flex items-center gap-2">
            {['Features','Install','Guide'].map(l => (
              <a key={l} href={`#${l.toLowerCase()}`} className={`text-sm px-3 py-1.5 rounded-lg transition-colors ${theme==='dark'?'text-gray-400 hover:text-white hover:bg-white/5':'text-gray-500 hover:text-gray-900 hover:bg-black/5'}`}>{l}</a>
            ))}
            <a href="https://github.com/rohitmore3192/narad" className={`text-sm px-3 py-1.5 rounded-lg transition-colors ${theme==='dark'?'text-gray-400 hover:text-white hover:bg-white/5':'text-gray-500 hover:text-gray-900 hover:bg-black/5'}`}>GitHub</a>
            <button onClick={toggleTheme} className={`w-9 h-9 rounded-lg border transition-colors flex items-center justify-center text-lg ${theme==='dark'?'border-white/10 text-gray-400 hover:text-white':'border-black/10 text-gray-500 hover:text-gray-900'}`}>
              {theme === 'dark' ? '☀' : '☾'}
            </button>
          </div>
        </div>
      </nav>

      {/* Hero */}
      <section className="relative pt-40 pb-32 text-center overflow-hidden">
        <div className="absolute inset-0 pointer-events-none" style={{ background: 'radial-gradient(ellipse at 50% 0%, rgba(59,130,246,0.12) 0%, transparent 60%), radial-gradient(ellipse at 80% 50%, rgba(139,92,246,0.06) 0%, transparent 50%)' }} />
        <div className="max-w-3xl mx-auto px-8 relative">
          <motion.div initial={{ opacity: 0, y: 20 }} animate={{ opacity: 1, y: 0 }} transition={{ duration: 0.6 }} className="inline-flex items-center gap-1.5 px-4 py-1.5 rounded-full bg-blue-500/10 border border-blue-500/20 text-blue-400 text-sm font-medium mb-6">
            <span className="w-1.5 h-1.5 rounded-full bg-green-500 animate-pulse" /> Open Source — MIT License
          </motion.div>
          <motion.h1 initial={{ opacity: 0, y: 30 }} animate={{ opacity: 1, y: 0 }} transition={{ delay: 0.15, duration: 0.7 }} className="text-[clamp(40px,6vw,68px)] font-black tracking-[-2.5px] leading-[1.05] mb-6">
            The <span className="bg-gradient-to-r from-blue-500 via-purple-500 to-cyan-500 bg-clip-text text-transparent">Infrastructure</span><br/>Operating System
          </motion.h1>
          <motion.p initial={{ opacity: 0, y: 20 }} animate={{ opacity: 1, y: 0 }} transition={{ delay: 0.3, duration: 0.6 }} className={`text-[clamp(16px,2vw,19px)] max-w-xl mx-auto mb-12 ${theme==='dark'?'text-gray-400':'text-gray-500'}`}>
            Connect every server. Manage every process. Deploy every application. One dashboard. One agent. Zero open ports.
          </motion.p>
          <motion.div initial={{ opacity: 0, y: 20 }} animate={{ opacity: 1, y: 0 }} transition={{ delay: 0.45 }} className="flex gap-4 justify-center flex-wrap">
            <a href="#install" className="px-7 py-3.5 bg-blue-500 hover:bg-blue-600 text-white rounded-xl font-semibold text-sm transition-all hover:-translate-y-0.5 hover:shadow-lg hover:shadow-blue-500/25 no-underline">Get Started</a>
            <a href="https://github.com/rohitmore3192/narad" className={`px-7 py-3.5 rounded-xl font-semibold text-sm border transition-all hover:-translate-y-0.5 no-underline ${theme==='dark'?'bg-white/5 border-white/10 text-gray-200 hover:bg-white/10':'bg-black/3 border-black/10 text-gray-700 hover:bg-black/5'}`}>View on GitHub</a>
          </motion.div>
        </div>
      </section>

      {/* Stats */}
      <section className="pb-20 -mt-10">
        <div className="max-w-6xl mx-auto px-8">
          <div className="grid grid-cols-2 md:grid-cols-5 gap-4">
            {[
              { v: '160+', l: 'API Endpoints', c: 'bg-gradient-to-r from-blue-500 to-purple-600 bg-clip-text text-transparent' },
              { v: '21', l: 'Plugins', c: 'text-green-500' },
              { v: '20', l: 'AI Agents', c: 'text-purple-500' },
              { v: '36', l: 'Dashboard Pages', c: 'text-cyan-500' },
              { v: '34', l: 'MCP Tools', c: 'text-blue-500' },
            ].map((s, i) => (
              <motion.div key={s.l} custom={i} variants={fadeUp} initial="hidden" whileInView="visible" viewport={{ once: true }}
                className={`rounded-2xl border p-6 text-center backdrop-blur-xl transition-all hover:-translate-y-1 cursor-default ${theme==='dark'?'bg-white/[0.03] border-white/5 hover:border-blue-500/30':'bg-white border-black/5 hover:border-blue-500/30 shadow-sm'}`}>
                <div className={`text-2xl font-extrabold mb-1 ${s.c}`}>{s.v}</div>
                <div className={`text-xs font-medium ${theme==='dark'?'text-gray-500':'text-gray-400'}`}>{s.l}</div>
              </motion.div>
            ))}
          </div>
        </div>
      </section>

      {/* How it Works */}
      <section className="py-20">
        <div className="max-w-6xl mx-auto px-8">
          <motion.div initial="hidden" whileInView="visible" viewport={{ once: true }} variants={fadeUp} className="text-center mb-14">
            <div className="text-xs font-bold uppercase tracking-widest text-blue-500 mb-4">How It Works</div>
            <h2 className="text-[clamp(28px,4vw,38px)] font-extrabold tracking-[-1px] mb-4">Four steps to complete control</h2>
            <p className={`text-base max-w-md mx-auto ${theme==='dark'?'text-gray-400':'text-gray-500'}`}>From zero to managing your entire infrastructure in minutes.</p>
          </motion.div>
          <div className="grid grid-cols-1 md:grid-cols-4 gap-4">
            {[
              { n: '1', t: 'Install NCC', d: 'One command. Docker Compose starts PostgreSQL, Redis, NATS, and the Control Center.' },
              { n: '2', t: 'Deploy Agents', d: 'Run one command per server. Auto-detects OS, PM2, IIS, Docker. Self-registers.' },
              { n: '3', t: 'Connect Tunnels', d: 'WireGuard mesh auto-negotiated. Encrypted, zero open ports. Instant.' },
              { n: '4', t: 'Manage Everything', d: 'Dashboard shows all servers, processes, tunnels. AI copilot answers questions.' },
            ].map((s, i) => (
              <motion.div key={s.n} custom={i} variants={fadeUp} initial="hidden" whileInView="visible" viewport={{ once: true }}
                className={`rounded-2xl border p-8 text-center backdrop-blur-xl transition-all hover:-translate-y-1 cursor-default ${theme==='dark'?'bg-white/[0.03] border-white/5 hover:border-blue-500/30':'bg-white border-black/5 hover:border-blue-500/30 shadow-sm'}`}>
                <div className="w-10 h-10 rounded-full bg-gradient-to-r from-blue-500 to-purple-600 inline-flex items-center justify-center text-white font-extrabold text-base mb-4">{s.n}</div>
                <h3 className="font-bold text-sm mb-2">{s.t}</h3>
                <p className={`text-xs leading-relaxed ${theme==='dark'?'text-gray-400':'text-gray-500'}`}>{s.d}</p>
              </motion.div>
            ))}
          </div>
        </div>
      </section>

      {/* Features */}
      <section id="features" className="py-20">
        <div className="max-w-6xl mx-auto px-8">
          <motion.div initial="hidden" whileInView="visible" viewport={{ once: true }} variants={fadeUp} className="mb-14">
            <div className="text-xs font-bold uppercase tracking-widest text-blue-500 mb-4">Capabilities</div>
            <h2 className="text-[clamp(28px,4vw,38px)] font-extrabold tracking-[-1px] mb-4">Everything you need</h2>
            <p className={`text-base max-w-md ${theme==='dark'?'text-gray-400':'text-gray-500'}`}>One platform replaces your entire toolchain.</p>
          </motion.div>
          <div className="grid sm:grid-cols-2 lg:grid-cols-3 gap-5">
            {[
              { i: '🖥', c: 'bg-blue-500/10 text-blue-500', t: 'Universal Server Management', d: 'Auto-discover servers across Windows and Linux. Real-time health at 250ms. Hardware inventory.' },
              { i: '📦', c: 'bg-purple-500/10 text-purple-500', t: 'Process & Runtime Control', d: 'PM2, IIS, Docker, Windows Services — unified. Start, stop, scale, logs, deploy across your fleet.' },
              { i: '🔒', c: 'bg-green-500/10 text-green-500', t: 'Encrypted WireGuard Tunnels', d: 'Zero-trust mesh across LAN, WAN, or internet. No inbound ports. mTLS 1.3. Auto-failover.' },
              { i: '🤖', c: 'bg-cyan-500/10 text-cyan-500', t: 'AI Infrastructure Copilot', d: '20 AI agents. Natural language queries. RCA, predictions. 34 MCP tools for AI assistants.' },
              { i: '⚡', c: 'bg-amber-500/10 text-amber-500', t: 'Self-Healing Automation', d: 'CPU spike → Auto-scale. Tunnel down → Failover. SSL expiring → Auto-renew. 7 rules.' },
              { i: '📊', c: 'bg-pink-500/10 text-pink-500', t: 'Knowledge Graph', d: 'Complete dependency graph. Instant blast radius. Find apps depending on Redis.' },
            ].map((f, i) => (
              <motion.div key={f.t} custom={i} variants={fadeUp} initial="hidden" whileInView="visible" viewport={{ once: true }}
                {...cardHover} className={`rounded-2xl border p-7 backdrop-blur-xl relative overflow-hidden group cursor-default ${theme==='dark'?'bg-white/[0.03] border-white/5 hover:border-blue-500/30':'bg-white border-black/5 hover:border-blue-500/30 shadow-sm'}`}>
                <div className="absolute top-0 inset-x-0 h-0.5 bg-gradient-to-r from-blue-500 to-purple-600 opacity-0 group-hover:opacity-100 transition-opacity" />
                <div className={`w-11 h-11 rounded-xl ${f.c} flex items-center justify-center text-xl mb-5`}>{f.i}</div>
                <h3 className="font-bold text-base mb-2">{f.t}</h3>
                <p className={`text-sm leading-relaxed ${theme==='dark'?'text-gray-400':'text-gray-500'}`}>{f.d}</p>
              </motion.div>
            ))}
          </div>
          <motion.div initial="hidden" whileInView="visible" viewport={{ once: true }} variants={fadeUp}
            className="grid grid-cols-2 sm:grid-cols-4 md:grid-cols-8 gap-3 mt-10">
            {['PM2','IIS','Docker','Windows Svcs','WireGuard','Port Mgmt','SSL','Proxy','PostgreSQL','Redis','RabbitMQ','Kafka','Marketplace','Blueprints','MCP Server','NATS'].map(l => (
              <div key={l} className={`flex items-center gap-2 px-3 py-2 rounded-lg text-xs transition-colors cursor-default ${theme==='dark'?'text-gray-400 bg-white/[0.02] hover:bg-white/5 hover:text-white':'text-gray-500 bg-black/[0.02] hover:bg-black/5 hover:text-gray-900'}`}>
                <span className="w-4 h-4 rounded-full bg-green-500/15 flex items-center justify-center text-[10px] text-green-500 shrink-0">✓</span>{l}
              </div>
            ))}
          </motion.div>
        </div>
      </section>

      {/* Comparison */}
      <section className="py-20">
        <div className="max-w-6xl mx-auto px-8">
          <motion.div initial="hidden" whileInView="visible" viewport={{ once: true }} variants={fadeUp} className="mb-14">
            <div className="text-xs font-bold uppercase tracking-widest text-blue-500 mb-4">Why Narad</div>
            <h2 className="text-[clamp(28px,4vw,38px)] font-extrabold tracking-[-1px] mb-4">One platform replaces everything</h2>
          </motion.div>
          <div className="grid md:grid-cols-2 gap-6">
            <motion.div initial="hidden" whileInView="visible" viewport={{ once: true }} variants={fadeScale}
              className={`rounded-2xl border p-8 backdrop-blur-xl ${theme==='dark'?'bg-white/[0.03] border-red-500/20':'bg-white border-red-500/15 shadow-sm'}`}>
              <h3 className="text-red-500 font-bold text-lg mb-4">Without Narad</h3>
              <ul className="space-y-2 text-sm">
                {['PM2 dashboard for Node.js','IIS Manager for .NET','Docker CLI / Portainer','WireGuard manual configs','Prometheus + Grafana setup','Separate backup scripts','5 different log viewers','Manual SSL renewal','Spreadsheets for inventory','No tunnel visibility'].map(l => (
                  <li key={l} className={`${theme==='dark'?'text-gray-400':'text-gray-500'}`}>{l}</li>
                ))}
              </ul>
            </motion.div>
            <motion.div initial="hidden" whileInView="visible" viewport={{ once: true }} variants={fadeScale}
              className={`rounded-2xl border p-8 backdrop-blur-xl ${theme==='dark'?'bg-white/[0.03] border-green-500/20':'bg-white border-green-500/15 shadow-sm'}`}>
              <h3 className="text-green-500 font-bold text-lg mb-4">With Narad</h3>
              <ul className="space-y-2 text-sm">
                {['One dashboard for everything','Auto-detects PM2, IIS, Docker','WireGuard in one click','Built-in Prometheus + Grafana','Automated backups + restore','Centralized log viewer','Auto-renewing SSL','Live server registry + health','AI copilot for troubleshooting','Full tunnel topology map'].map(l => (
                  <li key={l} className={`${theme==='dark'?'text-gray-400':'text-gray-500'}`}>{l}</li>
                ))}
              </ul>
            </motion.div>
          </div>
        </div>
      </section>

      {/* Install */}
      <section id="install" className="py-20">
        <div className="max-w-6xl mx-auto px-8">
          <motion.div initial="hidden" whileInView="visible" viewport={{ once: true }} variants={fadeUp} className="text-center mb-14">
            <div className="text-xs font-bold uppercase tracking-widest text-blue-500 mb-4">Get Started</div>
            <h2 className="text-[clamp(28px,4vw,38px)] font-extrabold tracking-[-1px] mb-4">One command. Done.</h2>
            <p className={`text-base ${theme==='dark'?'text-gray-400':'text-gray-500'}`}>Docker, PostgreSQL, Redis, NATS, NCC — auto-provisioned in 60 seconds.</p>
          </motion.div>
          <motion.div initial="hidden" whileInView="visible" viewport={{ once: true }} variants={fadeScale}
            className={`rounded-3xl border p-14 text-center relative overflow-hidden max-w-2xl mx-auto ${theme==='dark'?'bg-[#111827] border-white/5':'bg-[#F1F5F9] border-black/5'}`}>
            <div className="absolute top-0 inset-x-0 h-0.5 bg-gradient-to-r from-blue-500 to-purple-600" />
            <div className="flex gap-2 justify-center mb-6">
              {(['linux','windows'] as const).map(t => (
                <button key={t} onClick={() => setTab(t)}
                  className={`px-5 py-2 rounded-full text-sm font-semibold transition-all ${tab===t?'bg-blue-500 text-white':'bg-transparent border hover:border-gray-400 ' + (theme==='dark'?'border-white/10 text-gray-400':'border-black/10 text-gray-500')}`}>{t==='linux'?'Linux / macOS':'Windows'}</button>
              ))}
            </div>
            <AnimatePresence mode="wait">
              <motion.div key={tab} initial={{ opacity: 0, y: 10 }} animate={{ opacity: 1, y: 0 }} exit={{ opacity: 0, y: -10 }} transition={{ duration: 0.2 }}
                className={`rounded-xl border p-5 text-left relative font-mono text-sm ${theme==='dark'?'bg-[#0F172A] border-white/[0.08]':'bg-[#1E293B] border-white/10'}`}>
                <code className="text-green-500 leading-loose break-all">
                  {tab==='linux' ? <><span className="text-blue-400">$</span> curl -sSL https://narad.pages.dev/install.sh | bash</> :
                   <><span className="text-blue-400">PS&gt;</span> irm https://narad.pages.dev/install.ps1 | iex</>}
                </code>
                <button onClick={() => copyCode(tab==='linux' ? 'curl -sSL https://narad.pages.dev/install.sh | bash' : 'irm https://narad.pages.dev/install.ps1 | iex')}
                  className={`absolute top-3 right-3 px-3 py-1.5 rounded-md text-xs transition-colors ${theme==='dark'?'bg-white/5 border border-white/10 text-gray-400 hover:bg-white/10 hover:text-white':'bg-white/10 border border-white/10 text-gray-300 hover:bg-white/20 hover:text-white'}`}>Copy</button>
              </motion.div>
            </AnimatePresence>
            <p className={`text-sm mt-4 ${theme==='dark'?'text-gray-500':'text-gray-400'}`}>Opens http://localhost:8080 — login: admin@narad.ai / admin123</p>
          </motion.div>
        </div>
      </section>

      {/* Footer */}
      <footer className={`py-12 border-t ${theme==='dark'?'border-white/5':'border-black/5'}`}>
        <div className="max-w-6xl mx-auto px-8 text-center">
          <div className="flex gap-6 justify-center flex-wrap mb-4">
            {['Features','Install','Guide','GitHub','Docs'].map(l => (
              <a key={l} href={l==='GitHub'?'https://github.com/rohitmore3192/narad':l==='Docs'?'https://github.com/rohitmore3192/narad/tree/main/00_Project':`#${l.toLowerCase()}`}
                className={`text-sm transition-colors no-underline ${theme==='dark'?'text-gray-400 hover:text-white':'text-gray-500 hover:text-gray-900'}`}>{l}</a>
            ))}
          </div>
          <p className={`text-sm ${theme==='dark'?'text-gray-600':'text-gray-400'}`}>Narad Engine — Open Source (MIT)</p>
        </div>
      </footer>
    </div>
  )
}
