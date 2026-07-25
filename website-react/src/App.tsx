import { useState, useEffect, useRef, useCallback, useMemo } from 'react'
import { Routes, Route, Link, useLocation } from 'react-router-dom'
import { motion, AnimatePresence, useScroll, useTransform } from 'framer-motion'
import Lenis from 'lenis'

type Theme = 'dark' | 'light'

// Particle Hero
function ParticleHero({ theme }: { theme: Theme }) {
  const canvasRef = useRef<HTMLCanvasElement>(null)
  const particles = useMemo(() => Array.from({ length: 60 }, (_, i) => ({
    x: Math.random() * 100, y: Math.random() * 100, vx: (Math.random()-0.5)*0.3, vy: (Math.random()-0.5)*0.3,
    size: Math.random()*2+0.5, type: ['server','app','db','tunnel','port','pm2','iis','docker'][i%8],
    hue: [210,260,160,30,280,200,40,180][i%8]
  })), [])

  useEffect(() => {
    const canvas = canvasRef.current; if (!canvas) return
    const ctx = canvas.getContext('2d')!; let raf: number
    const resize = () => { canvas.width = window.innerWidth; canvas.height = window.innerHeight }
    resize(); window.addEventListener('resize', resize)
    const connected = new Set<string>()

    const animate = () => {
      ctx.clearRect(0, 0, canvas.width, canvas.height)
      particles.forEach((p, i) => {
        p.x += p.vx; p.y += p.vy
        if (p.x < 0 || p.x > 100) p.vx *= -1; if (p.y < 0 || p.y > 100) p.vy *= -1
        const px = (p.x/100) * canvas.width; const py = (p.y/100) * canvas.height
        ctx.beginPath(); ctx.arc(px, py, p.size, 0, Math.PI*2)
        ctx.fillStyle = connected.has(`${i}`) ? `hsla(${p.hue},80%,65%,0.8)` : `hsla(${p.hue},60%,50%,0.3)`
        ctx.fill()

        particles.slice(i+1).forEach((p2, j) => {
          const dx = (p.x - p2.x)/100*canvas.width; const dy = (p.y - p2.y)/100*canvas.height
          const dist = Math.sqrt(dx*dx+dy*dy)
          if (dist < 150) {
            const key = `${i}-${i+1+j}`
            ctx.beginPath(); ctx.moveTo(px, py); ctx.lineTo((p2.x/100)*canvas.width, (p2.y/100)*canvas.height)
            ctx.strokeStyle = `hsla(210,60%,50%,${0.15*(1-dist/150)})`; ctx.lineWidth = 0.5; ctx.stroke()
            connected.add(key)
          }
        })
      })
      raf = requestAnimationFrame(animate)
    }
    animate()
    return () => cancelAnimationFrame(raf)
  }, [particles])

  return <canvas ref={canvasRef} className="absolute inset-0 pointer-events-none" style={{ opacity: 0.5 }} />
}

// Terminal animation
function TerminalLine({ text, delay = 0 }: { text: string; delay?: number }) {
  return (
    <motion.div initial={{ opacity: 0, x: -10 }} whileInView={{ opacity: 1, x: 0 }} viewport={{ once: true }}
      transition={{ delay, duration: 0.3 }} className="font-mono text-sm">
      <span className="text-green-500">$</span> <span className="text-gray-300">{text}</span>
    </motion.div>
  )
}

// Main Landing Page
function LandingPage({ theme, toggleTheme }: { theme: Theme; toggleTheme: () => void }) {
  const { scrollYProgress } = useScroll()
  const opacity = useTransform(scrollYProgress, [0, 0.05], [1, 0])

  // Lenis smooth scroll
  useEffect(() => {
    const lenis = new Lenis({ duration: 1.2, easing: (t: number) => Math.min(1, 1.001 - Math.pow(2, -10 * t)) })
    const raf = (time: number) => { lenis.raf(time); requestAnimationFrame(raf) }
    requestAnimationFrame(raf)
    return () => lenis.destroy()
  }, [])

  return (
    <div className="min-h-screen bg-[#05070A] text-white transition-colors duration-300">
      <nav className="fixed top-0 inset-x-0 z-50 backdrop-blur-xl bg-[#05070A]/80 border-b border-white/5">
        <div className="max-w-6xl mx-auto px-8 h-16 flex items-center justify-between">
          <Link to="/" className="flex items-center gap-2.5 font-bold text-lg text-white no-underline">
            <div className="w-8 h-8 rounded-lg bg-gradient-to-br from-blue-500 to-purple-600 flex items-center justify-center text-white font-extrabold text-xs">N</div>
            Narad
          </Link>
          <div className="flex items-center gap-2">
            <Link to="/guide" className="text-sm px-3 py-1.5 rounded-lg text-gray-400 hover:text-white hover:bg-white/5 transition-colors">Guide</Link>
            <a href="https://github.com/rohitmore3192/narad" className="text-sm px-3 py-1.5 rounded-lg text-gray-400 hover:text-white hover:bg-white/5 transition-colors">GitHub</a>
            <button onClick={toggleTheme} className="w-9 h-9 rounded-lg border border-white/10 text-gray-400 hover:text-white transition-colors flex items-center justify-center text-lg">☀</button>
          </div>
        </div>
      </nav>

      {/* ====== HERO ====== */}
      <section className="relative h-screen flex items-center justify-center overflow-hidden">
        <ParticleHero theme={theme} />
        <motion.div style={{ opacity }} className="absolute inset-0 pointer-events-none">
          <div className="absolute top-1/2 left-1/2 -translate-x-1/2 -translate-y-1/2 text-center z-10">
            <motion.div initial={{ opacity: 0, scale: 0.8 }} animate={{ opacity: 1, scale: 1 }} transition={{ delay: 0.3, duration: 0.8 }}
              className="inline-flex items-center gap-2 px-4 py-1.5 rounded-full bg-blue-500/10 border border-blue-500/20 text-blue-400 text-sm mb-8">
              <span className="w-2 h-2 rounded-full bg-blue-400 animate-pulse" /> v1.0 — Open Source
            </motion.div>
            <motion.h1 initial={{ opacity: 0, y: 40 }} animate={{ opacity: 1, y: 0 }} transition={{ delay: 0.5, duration: 0.8 }}
              className="text-[clamp(48px,8vw,88px)] font-black tracking-[-3px] leading-[0.95] mb-6">
              Infrastructure<br />
              <span className="bg-gradient-to-r from-blue-400 via-purple-400 to-cyan-400 bg-clip-text text-transparent">Operating System</span>
            </motion.h1>
            <motion.p initial={{ opacity: 0 }} animate={{ opacity: 1 }} transition={{ delay: 1, duration: 0.8 }}
              className="text-lg text-gray-400 max-w-lg mx-auto mb-10">
              Connect every server. Manage every process. Deploy every application.
            </motion.p>
            <motion.div initial={{ opacity: 0, y: 20 }} animate={{ opacity: 1, y: 0 }} transition={{ delay: 1.3 }}
              className="flex gap-4 justify-center flex-wrap">
              <motion.a whileHover={{ scale: 1.03 }} whileTap={{ scale: 0.97 }} href="#install"
                className="px-8 py-3.5 bg-blue-500 hover:bg-blue-600 text-white rounded-xl font-semibold text-sm no-underline transition-colors">Get Started</motion.a>
              <motion.a whileHover={{ scale: 1.03 }} whileTap={{ scale: 0.97 }} href="https://github.com/rohitmore3192/narad"
                className="px-8 py-3.5 bg-white/5 hover:bg-white/10 border border-white/10 text-white rounded-xl font-semibold text-sm no-underline transition-colors">GitHub</motion.a>
            </motion.div>
          </div>
        </motion.div>
        <motion.div style={{ opacity: useTransform(scrollYProgress, [0, 0.02], [0.6, 0]) }}
          className="absolute bottom-10 left-1/2 -translate-x-1/2 text-gray-600 text-sm">Scroll to explore ↓</motion.div>
      </section>

      {/* ====== PROBLEM: Infrastructure Chaos ====== */}
      <section className="py-32 relative">
        <div className="max-w-6xl mx-auto px-8">
          <motion.div initial={{ opacity: 0 }} whileInView={{ opacity: 1 }} viewport={{ once: true }} className="text-center mb-20">
            <div className="text-xs font-bold uppercase tracking-[0.3em] text-red-400 mb-6">The Problem</div>
            <h2 className="text-[clamp(36px,5vw,56px)] font-black tracking-[-2px] leading-[1.1] mb-6">
              Infrastructure<br /><span className="text-red-400">Chaos</span>
            </h2>
            <p className="text-gray-500 text-lg max-w-lg mx-auto">Ten tools. Five dashboards. Zero visibility. Your infrastructure is scattered across PM2, IIS, Docker, WireGuard, and monitoring tools that don't talk to each other.</p>
          </motion.div>

          <div className="grid grid-cols-2 md:grid-cols-5 gap-4 max-w-3xl mx-auto">
            {['PM2 Dashboard','IIS Manager','Docker CLI','WireGuard Configs','Prometheus','Grafana','5 Log Viewers','SSL Renewals','Backup Scripts','Spreadsheets'].map((t, i) => (
              <motion.div key={t} initial={{ opacity: 0, y: 20 }} whileInView={{ opacity: 1, y: 0 }} viewport={{ once: true }}
                transition={{ delay: i * 0.05 }} className="bg-red-500/5 border border-red-500/10 rounded-xl p-4 text-center text-xs text-red-400 font-medium">
                {t}
              </motion.div>
            ))}
          </div>
        </div>
      </section>

      {/* ====== NARAD AWAKENS ====== */}
      <section className="py-32 relative bg-[#0A0E13]">
        <div className="max-w-6xl mx-auto px-8 text-center">
          <motion.div initial={{ opacity: 0, scale: 0.9 }} whileInView={{ opacity: 1, scale: 1 }} viewport={{ once: true }} transition={{ duration: 0.8 }}>
            <div className="text-xs font-bold uppercase tracking-[0.3em] text-blue-400 mb-6">The Solution</div>
            <h2 className="text-[clamp(36px,5vw,56px)] font-black tracking-[-2px] leading-[1.1] mb-6">Narad <span className="text-blue-400">Awakens</span></h2>
            <p className="text-gray-500 text-lg max-w-lg mx-auto mb-16">One platform. One agent. One dashboard. Your entire infrastructure, unified and intelligent.</p>
          </motion.div>

          <div className="grid grid-cols-1 md:grid-cols-4 gap-6 max-w-4xl mx-auto">
            {[
              { n: '1', t: 'Install Agent', d: 'One command per server. Auto-detects everything.' },
              { n: '2', t: 'Connect Mesh', d: 'WireGuard tunnels auto-negotiated. Encrypted.' },
              { n: '3', t: 'AI Understands', d: 'Your infrastructure becomes a knowledge graph.' },
              { n: '4', t: 'Self-Heals', d: 'Automation engine manages itself.' },
            ].map((s, i) => (
              <motion.div key={s.n} initial={{ opacity: 0, y: 30 }} whileInView={{ opacity: 1, y: 0 }} viewport={{ once: true }}
                transition={{ delay: i * 0.15 }} className="text-center">
                <motion.div whileHover={{ scale: 1.1 }} className="w-14 h-14 rounded-2xl bg-gradient-to-br from-blue-500 to-purple-600 inline-flex items-center justify-center text-white font-extrabold text-xl mb-4">{s.n}</motion.div>
                <h3 className="font-bold text-white mb-2">{s.t}</h3>
                <p className="text-sm text-gray-500">{s.d}</p>
              </motion.div>
            ))}
          </div>
        </div>
      </section>

      {/* ====== LIVE GRAPH ====== */}
      <section className="py-32">
        <div className="max-w-6xl mx-auto px-8">
          <motion.div initial={{ opacity: 0 }} whileInView={{ opacity: 1 }} viewport={{ once: true }} className="text-center mb-16">
            <div className="text-xs font-bold uppercase tracking-[0.3em] text-cyan-400 mb-6">Live Architecture</div>
            <h2 className="text-[clamp(36px,5vw,48px)] font-black tracking-[-2px] mb-4">Infrastructure Object Model</h2>
            <p className="text-gray-500 text-lg">Every entity in your infrastructure is connected in a live knowledge graph.</p>
          </motion.div>

          <svg viewBox="0 0 800 300" className="w-full max-w-3xl mx-auto">
            {[
              { from: [400,20], to: [200,80], text: 'Server', x: 160, y: 70, color: '#3B82F6' },
              { from: [400,20], to: [600,80], text: 'Server', x: 560, y: 70, color: '#3B82F6' },
              { from: [200,80], to: [100,160], text: 'PM2', x: 60, y: 155, color: '#8B5CF6' },
              { from: [200,80], to: [300,160], text: 'Docker', x: 260, y: 155, color: '#06B6D4' },
              { from: [600,80], to: [500,160], text: 'IIS', x: 460, y: 155, color: '#F59E0B' },
              { from: [600,80], to: [700,160], text: 'Tunnel', x: 660, y: 155, color: '#22C55E' },
              { from: [100,160], to: [50,240], text: 'Port', x: 10, y: 245, color: '#EC4899' },
              { from: [100,160], to: [180,240], text: 'App', x: 140, y: 245, color: '#6366F1' },
              { from: [500,160], to: [420,240], text: 'Database', x: 380, y: 245, color: '#14B8A6' },
              { from: [500,160], to: [580,240], text: 'SSL', x: 540, y: 245, color: '#F97316' },
              { from: [400,20], to: [400,-10], text: 'NCC', x: 370, y: -20, color: '#A78BFA' },
            ].map((link, i) => (
              <g key={i}>
                <motion.line x1={link.from[0]} y1={link.from[1]} x2={link.to[0]} y2={link.to[1]}
                  initial={{ pathLength: 0, opacity: 0 }} whileInView={{ pathLength: 1, opacity: 1 }} viewport={{ once: true }}
                  transition={{ delay: i * 0.1, duration: 0.6 }} stroke={link.color} strokeWidth={1.5} strokeOpacity={0.4} />
                <motion.circle cx={link.to[0]} cy={link.to[1]} r={5} initial={{ scale: 0 }} whileInView={{ scale: 1 }}
                  viewport={{ once: true }} transition={{ delay: i * 0.1 + 0.3 }} fill={link.color} />
                <motion.text x={link.x} y={link.y} initial={{ opacity: 0 }} whileInView={{ opacity: 1 }}
                  viewport={{ once: true }} transition={{ delay: i * 0.1 + 0.5 }} fill={link.color} fontSize={12} fontWeight={600} fontFamily="Inter,sans-serif">{link.text}</motion.text>
              </g>
            ))}
            <motion.circle cx={400} cy={20} r={8} initial={{ scale: 0 }} whileInView={{ scale: 1 }} viewport={{ once: true }}
              transition={{ duration: 0.4 }} fill="#A78BFA">
              <animate attributeName="r" values="8;12;8" dur="2s" repeatCount="indefinite" />
            </motion.circle>
          </svg>
        </div>
      </section>

      {/* ====== AI COPILOT ====== */}
      <section className="py-32 bg-[#0A0E13]">
        <div className="max-w-6xl mx-auto px-8">
          <div className="grid md:grid-cols-2 gap-16 items-center">
            <motion.div initial={{ opacity: 0, x: -30 }} whileInView={{ opacity: 1, x: 0 }} viewport={{ once: true }}>
              <div className="text-xs font-bold uppercase tracking-[0.3em] text-purple-400 mb-6">AI Copilot</div>
              <h2 className="text-[clamp(32px,4vw,48px)] font-black tracking-[-2px] leading-[1.1] mb-6">
                Your Infrastructure<br /><span className="text-purple-400">Engineer</span>
              </h2>
              <p className="text-gray-500 text-lg mb-6">20 specialized AI agents. Ask questions in natural language. Get root cause analysis, predictions, and recommendations instantly.</p>
              <div className="space-y-2 text-sm text-gray-400">
                {['Why is Server-4 slow?','Which apps depend on PostgreSQL?','Show SSL certs expiring this week','Predict next month RAM usage','Recommend infrastructure optimizations'].map((q, i) => (
                  <motion.div key={i} initial={{ opacity: 0, x: -10 }} whileInView={{ opacity: 1, x: 0 }} viewport={{ once: true }}
                    transition={{ delay: i * 0.1 }} className="flex items-center gap-2">
                    <span className="text-purple-400">▸</span> {q}
                  </motion.div>
                ))}
              </div>
            </motion.div>
            <motion.div initial={{ opacity: 0, x: 30 }} whileInView={{ opacity: 1, x: 0 }} viewport={{ once: true }}
              className="bg-[#0F172A] border border-white/5 rounded-2xl p-6 shadow-2xl">
              <div className="flex items-center gap-2 mb-4 pb-3 border-b border-white/5">
                <div className="w-3 h-3 rounded-full bg-red-500" /><div className="w-3 h-3 rounded-full bg-yellow-500" /><div className="w-3 h-3 rounded-full bg-green-500" />
                <span className="text-xs text-gray-500 ml-2">AI Copilot</span>
              </div>
              <div className="space-y-3">
                <TerminalLine text="analyze --server web-prod-04" delay={0} />
                <motion.div initial={{ opacity: 0 }} whileInView={{ opacity: 1 }} viewport={{ once: true }} transition={{ delay: 0.5 }}
                  className="text-xs text-purple-400 pl-4">▸ 3 agents analyzing...</motion.div>
                <TerminalLine text="CPU: 92% (spiked at 14:32)" delay={1} />
                <TerminalLine text="RAM: 6.2 GB (order-matcher)" delay={1.3} />
                <TerminalLine text="Root cause: deployment v2.3.7" delay={1.6} />
                <motion.div initial={{ opacity: 0 }} whileInView={{ opacity: 1 }} viewport={{ once: true }} transition={{ delay: 2 }}
                  className="text-xs text-green-400 pl-4 mt-2">✓ Recommendation: Rollback to v2.3.6</motion.div>
              </div>
            </motion.div>
          </div>
        </div>
      </section>

      {/* ====== RUNTIME PLATFORM ====== */}
      <section className="py-32">
        <div className="max-w-6xl mx-auto px-8 text-center">
          <motion.div initial={{ opacity: 0 }} whileInView={{ opacity: 1 }} viewport={{ once: true }}>
            <div className="text-xs font-bold uppercase tracking-[0.3em] text-emerald-400 mb-6">Runtime Platform</div>
            <h2 className="text-[clamp(32px,4vw,48px)] font-black tracking-[-2px] mb-4">Any Runtime. One Platform.</h2>
            <p className="text-gray-500 text-lg max-w-lg mx-auto mb-16">Narad auto-detects your runtime and manages it through a unified abstraction layer. PM2, IIS, Docker — same interface.</p>
          </motion.div>
          <div className="flex justify-center gap-4 flex-wrap">
            {[
              { r: 'Node.js', m: 'PM2', c: 'from-green-500/20 to-green-500/5 border-green-500/20 text-green-400' },
              { r: '.NET', m: 'IIS', c: 'from-blue-500/20 to-blue-500/5 border-blue-500/20 text-blue-400' },
              { r: 'Docker', m: 'Container', c: 'from-cyan-500/20 to-cyan-500/5 border-cyan-500/20 text-cyan-400' },
              { r: 'Python', m: 'systemd', c: 'from-yellow-500/20 to-yellow-500/5 border-yellow-500/20 text-yellow-400' },
              { r: 'Java', m: 'systemd', c: 'from-orange-500/20 to-orange-500/5 border-orange-500/20 text-orange-400' },
              { r: 'Go', m: 'Binary', c: 'from-sky-500/20 to-sky-500/5 border-sky-500/20 text-sky-400' },
            ].map((rt, i) => (
              <motion.div key={rt.r} initial={{ opacity: 0, y: 20 }} whileInView={{ opacity: 1, y: 0 }} viewport={{ once: true }}
                transition={{ delay: i * 0.1 }} whileHover={{ y: -4 }}
                className={`bg-gradient-to-b ${rt.c} border rounded-2xl px-8 py-6 text-center`}>
                <div className="text-2xl font-bold mb-2">{rt.r}</div>
                <div className="text-xs opacity-60">via {rt.m}</div>
              </motion.div>
            ))}
          </div>
        </div>
      </section>

      {/* ====== INSTALL ====== */}
      <section id="install" className="py-32 bg-[#0A0E13]">
        <div className="max-w-6xl mx-auto px-8 text-center">
          <motion.div initial={{ opacity: 0 }} whileInView={{ opacity: 1 }} viewport={{ once: true }}>
            <div className="text-xs font-bold uppercase tracking-[0.3em] text-blue-400 mb-6">Get Started</div>
            <h2 className="text-[clamp(32px,4vw,48px)] font-black tracking-[-2px] mb-4">One command. Done.</h2>
            <p className="text-gray-500 text-lg mb-12">Docker Compose starts PostgreSQL, Redis, NATS, and NCC. Ready in 60 seconds.</p>
          </motion.div>
          <motion.div initial={{ opacity: 0, scale: 0.95 }} whileInView={{ opacity: 1, scale: 1 }} viewport={{ once: true }}
            className="bg-[#0F172A] border border-white/5 rounded-2xl p-6 max-w-lg mx-auto text-left">
            <code className="text-green-400 text-sm font-mono">$ curl -sSL https://narad.pages.dev/install.sh | bash</code>
          </motion.div>
          <p className="text-gray-600 text-sm mt-4">Opens http://localhost:9099 — login: admin@narad.ai / admin123</p>
        </div>
      </section>

      <footer className="py-12 border-t border-white/5 text-center">
        <div className="max-w-6xl mx-auto px-8">
          <div className="flex gap-6 justify-center flex-wrap mb-4">
            <Link to="/guide" className="text-sm text-gray-500 hover:text-gray-300 transition-colors">Guide</Link>
            <a href="https://github.com/rohitmore3192/narad" className="text-sm text-gray-500 hover:text-gray-300 transition-colors">GitHub</a>
          </div>
          <p className="text-sm text-gray-600">Narad Engine — Open Source (MIT)</p>
        </div>
      </footer>
    </div>
  )
}

// Guide Page
function GuidePage() {
  return (
    <div className="min-h-screen bg-[#05070A] text-white">
      <nav className="fixed top-0 inset-x-0 z-50 backdrop-blur-xl bg-[#05070A]/80 border-b border-white/5">
        <div className="max-w-6xl mx-auto px-8 h-16 flex items-center justify-between">
          <Link to="/" className="flex items-center gap-2.5 font-bold text-lg text-white no-underline">
            <div className="w-8 h-8 rounded-lg bg-gradient-to-br from-blue-500 to-purple-600 flex items-center justify-center text-white font-extrabold text-xs">N</div>
            Narad
          </Link>
          <div className="flex items-center gap-2">
            <Link to="/" className="text-sm px-3 py-1.5 rounded-lg text-gray-400 hover:text-white transition-colors">Home</Link>
            <a href="https://github.com/rohitmore3192/narad" className="text-sm px-3 py-1.5 rounded-lg text-gray-400 hover:text-white transition-colors">GitHub</a>
          </div>
        </div>
      </nav>

      <div className="pt-24 pb-20 max-w-4xl mx-auto px-8">
        <motion.div initial={{ opacity: 0, y: 20 }} animate={{ opacity: 1, y: 0 }} className="mb-16">
          <h1 className="text-4xl font-black tracking-[-1px] mb-4">User Guide</h1>
          <p className="text-gray-400 text-lg">Everything you need to go from zero to managing your infrastructure.</p>
        </motion.div>

        <div className="space-y-16 text-gray-300">
          {[
            { t: 'Quick Start', c: <><ol className="list-decimal pl-6 space-y-2"><li>Run install command</li><li>Open http://localhost:9099</li><li>Login: admin@narad.ai / admin123</li><li>Change password in Settings</li><li>Go to Install Agent → copy command → run on each server</li></ol></> },
            { t: 'Installing Agents', c: <><p className="mb-4">Each server needs the Narad Agent. The agent auto-detects your server's OS, CPU, RAM, PM2 processes, IIS sites, Docker containers, and installed runtimes.</p><div className="bg-[#0F172A] border border-white/5 rounded-xl p-4 font-mono text-sm text-green-400 mb-4">$ curl -sSL http://YOUR_NCC_IP:9099/api/v1/agent/install.sh | bash</div><p>The agent generates its own config, registers with NCC, and installs itself as a systemd service (Linux) or Windows Service.</p></> },
            { t: 'Managing Applications', c: <div className="space-y-6"><div><h3 className="text-white font-bold mb-2">PM2 (Node.js)</h3><p>All PM2 processes are auto-discovered. Use the PM2 Manager page to start, stop, restart, scale, and view logs for any process across any server.</p></div><div><h3 className="text-white font-bold mb-2">IIS (.NET)</h3><p>IIS sites and app pools appear automatically on Windows servers. Manage sites, bindings, and SSL from the dashboard.</p></div><div><h3 className="text-white font-bold mb-2">Docker</h3><p>Containers are auto-detected. View stats, logs, and control containers from the dashboard.</p></div></div> },
            { t: 'WireGuard Tunnels', c: <><p className="mb-4">Tunnels are auto-negotiated between agents. NCC allocates IPs from the 100.64.0.0/10 subnet. Each server gets a WireGuard IP. Applications communicate through these IPs — fully encrypted with ChaCha20-Poly1305, no open firewall ports needed.</p><p>To create a tunnel manually: Connections → New Connection → select source and destination.</p></> },
            { t: 'AI Copilot', c: <><p className="mb-4">Open AI Copilot from the sidebar. Ask questions like:</p><ul className="list-disc pl-6 space-y-1 mb-4"><li>Why is Server-4 slow?</li><li>Which applications depend on PostgreSQL?</li><li>Show SSL certificates expiring this month</li><li>Predict disk usage for next month</li></ul><p>20 specialized AI agents analyze your infrastructure in real-time.</p></> },
            { t: 'Automation Rules', c: <div className="overflow-x-auto"><table className="w-full text-sm"><thead><tr className="border-b border-white/10"><th className="text-left py-2 text-white">Rule</th><th className="text-left py-2 text-white">Trigger</th><th className="text-left py-2 text-white">Action</th></tr></thead><tbody>{[['CPU Spike','CPU &gt; 90%','Scale PM2 → Notify'],['Memory Leak','RAM &gt; 85%','Notify → Restart'],['Disk Low','Disk &gt; 85%','Rotate logs → Notify'],['Tunnel Down','Failed','Reconnect → Failover'],['SSL Expiring','&lt; 7 days','Auto-renew → Notify'],['PM2 Crash','Crashed','Auto-restart → Notify']].map((r,i)=><tr key={i} className="border-b border-white/5"><td className="py-2">{r[0]}</td><td className="py-2 text-gray-400">{r[1]}</td><td className="py-2 text-gray-400">{r[2]}</td></tr>)}</tbody></table></div> },
            { t: 'MCP Integration', c: <><p className="mb-4">Narad includes an MCP server with 34 tools for AI coding assistants.</p><div className="bg-[#0F172A] border border-white/5 rounded-xl p-4 font-mono text-xs text-gray-300 mb-4">{`{"mcpServers":{"narad":{"command":"narad-mcp","env":{"NARAD_NCC_URL":"http://localhost:9099","NARAD_NCC_TOKEN":"your-token"}}}}`}</div><p>Supports: Claude Code, OpenCode, Cursor, Windsurf, Antigravity, Codex, VS Code, Continue.</p></> },
            { t: 'Default Ports', c: <div className="overflow-x-auto"><table className="w-full text-sm"><thead><tr className="border-b border-white/10"><th className="text-left py-2 text-white">Service</th><th className="text-left py-2 text-white">Port</th></tr></thead><tbody>{[['NCC Dashboard','9099'],['NCC gRPC','8443'],['PostgreSQL','5432'],['Redis','6379'],['NATS','4222'],['Prometheus','9090'],['Grafana','3000'],['Agent Proxy','9000'],['WireGuard','51820']].map((r,i)=><tr key={i} className="border-b border-white/5"><td className="py-2">{r[0]}</td><td className="py-2 text-gray-400 font-mono">{r[1]}</td></tr>)}</tbody></table></div> },
          ].map((section, i) => (
            <motion.div key={i} initial={{ opacity: 0, y: 20 }} whileInView={{ opacity: 1, y: 0 }} viewport={{ once: true }}>
              <h2 className="text-2xl font-extrabold text-white mb-4">{section.t}</h2>
              {section.c}
            </motion.div>
          ))}
        </div>
      </div>
    </div>
  )
}

export default function App() {
  const [theme, setTheme] = useState<Theme>(() => (localStorage.getItem('narad-theme') as Theme) || 'dark')
  useEffect(() => { localStorage.setItem('narad-theme', theme) }, [theme])
  const toggleTheme = () => setTheme(t => t === 'dark' ? 'light' : 'dark')

  return (
    <Routes>
      <Route path="/" element={<LandingPage theme={theme} toggleTheme={toggleTheme} />} />
      <Route path="/guide" element={<GuidePage />} />
    </Routes>
  )
}
