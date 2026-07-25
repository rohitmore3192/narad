import { useState, useEffect, useRef, useCallback, useMemo } from 'react'
import { Routes, Route, Link } from 'react-router-dom'
import { motion, AnimatePresence, useScroll, useTransform } from 'framer-motion'
import Lenis from 'lenis'

type Theme = 'dark' | 'light'

// 3D Floating Orbs Background
function FloatingOrbs() {
  return (
    <div className="fixed inset-0 pointer-events-none overflow-hidden z-0">
      {[
        { size: 600, color: 'rgba(59,130,246,0.03)', x: '10%', y: '20%', dur: 20, delay: 0 },
        { size: 400, color: 'rgba(139,92,246,0.04)', x: '80%', y: '60%', dur: 25, delay: 2 },
        { size: 500, color: 'rgba(6,182,212,0.03)', x: '50%', y: '80%', dur: 22, delay: 5 },
        { size: 300, color: 'rgba(34,197,94,0.03)', x: '70%', y: '10%', dur: 18, delay: 8 },
        { size: 450, color: 'rgba(245,158,11,0.02)', x: '30%', y: '50%', dur: 24, delay: 3 },
      ].map((orb, i) => (
        <div key={i} className="absolute rounded-full blur-3xl animate-float"
          style={{ width: orb.size, height: orb.size, background: `radial-gradient(circle, ${orb.color}, transparent 70%)`,
            left: orb.x, top: orb.y, animationDuration: `${orb.dur}s`, animationDelay: `${orb.delay}s` }} />
      ))}
    </div>
  )
}

// Particle Hero with glowing connections
function ParticleHero() {
  const canvasRef = useRef<HTMLCanvasElement>(null)
  const particles = useMemo(() => Array.from({ length: 80 }, (_, i) => ({
    x: Math.random() * 100, y: Math.random() * 100,
    vx: (Math.random()-0.5)*0.4, vy: (Math.random()-0.5)*0.4,
    size: Math.random()*2.5+0.5, hue: [210,260,160,30,280,200,40,180][i%8],
    type: ['server','app','db','tunnel','port','pm2','iis','docker'][i%8]
  })), [])

  useEffect(() => {
    const canvas = canvasRef.current; if (!canvas) return
    const ctx = canvas.getContext('2d')!; let raf: number
    const resize = () => { canvas.width = window.innerWidth; canvas.height = window.innerHeight }
    resize(); window.addEventListener('resize', resize)

    const animate = () => {
      ctx.clearRect(0, 0, canvas.width, canvas.height)
      // Glow effect
      ctx.shadowBlur = 15; ctx.shadowColor = 'rgba(59,130,246,0.3)'
      particles.forEach((p, i) => {
        p.x += p.vx; p.y += p.vy
        if (p.x < 0 || p.x > 100) p.vx *= -1; if (p.y < 0 || p.y > 100) p.vy *= -1
        const px = (p.x/100) * canvas.width; const py = (p.y/100) * canvas.height

        // Glow circle
        const grad = ctx.createRadialGradient(px, py, 0, px, py, p.size*3)
        grad.addColorStop(0, `hsla(${p.hue},80%,65%,0.6)`); grad.addColorStop(1, `hsla(${p.hue},80%,65%,0)`)
        ctx.beginPath(); ctx.arc(px, py, p.size*3, 0, Math.PI*2); ctx.fillStyle = grad; ctx.fill()

        // Core
        ctx.beginPath(); ctx.arc(px, py, p.size, 0, Math.PI*2)
        ctx.fillStyle = `hsla(${p.hue},80%,65%,0.9)`; ctx.fill()

        // Connections with glow
        particles.slice(i+1).forEach((p2, j) => {
          const dx = (p.x-p2.x)/100*canvas.width; const dy = (p.y-p2.y)/100*canvas.height
          const dist = Math.sqrt(dx*dx+dy*dy)
          if (dist < 180) {
            ctx.beginPath(); ctx.moveTo(px, py); ctx.lineTo((p2.x/100)*canvas.width, (p2.y/100)*canvas.height)
            const alpha = 0.2*(1-dist/180)
            ctx.strokeStyle = `hsla(210,60%,50%,${alpha})`; ctx.lineWidth = 0.5
            ctx.shadowBlur = 8; ctx.shadowColor = `hsla(210,60%,50%,${alpha})`
            ctx.stroke()
          }
        })
        ctx.shadowBlur = 0
      })
      raf = requestAnimationFrame(animate)
    }
    animate(); return () => cancelAnimationFrame(raf)
  }, [particles])

  return <canvas ref={canvasRef} className="absolute inset-0 pointer-events-none z-0" style={{ opacity: 0.7 }} />
}

// 3D Isometric Card with perspective
function IsometricCard({ children, className = '', style = {} }: { children: React.ReactNode; className?: string; style?: React.CSSProperties }) {
  return (
    <motion.div className={`${className}`} style={{ perspective: '1000px', ...style }}
      whileHover={{ rotateX: 2, rotateY: -2, scale: 1.02 }} transition={{ duration: 0.3 }}>
      <div className="w-full h-full" style={{ transformStyle: 'preserve-3d' }}>
        {children}
      </div>
    </motion.div>
  )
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
      <section className="relative h-screen flex items-center justify-center overflow-hidden bg-[#05070A]">
        <ParticleHero />
        <FloatingOrbs />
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

      {/* ====== TOPOLOGY DIAGRAM ====== */}
      <section className="py-32 bg-[#0A0E13] overflow-hidden">
        <div className="max-w-6xl mx-auto px-8 text-center">
          <motion.div initial={{ opacity: 0 }} whileInView={{ opacity: 1 }} viewport={{ once: true }} className="mb-16">
            <div className="text-xs font-bold uppercase tracking-[0.3em] text-blue-400 mb-6">Architecture</div>
            <h2 className="text-[clamp(32px,4vw,48px)] font-black tracking-[-2px] mb-4">Infrastructure Operating System</h2>
            <p className="text-gray-500 text-lg">Five planes. One platform. Every server, application, and tunnel connected.</p>
          </motion.div>

          {/* Animated topology SVG */}
          <svg viewBox="0 0 900 500" className="w-full max-w-4xl mx-auto">
            {/* UX Plane */}
            <motion.rect x="20" y="10" width="860" height="65" rx="10" initial={{ opacity: 0 }} whileInView={{ opacity: 1 }} viewport={{ once: true }}
              fill="rgba(59,130,246,0.05)" stroke="rgba(59,130,246,0.2)" strokeWidth="1" />
            <motion.text x="450" y="36" textAnchor="middle" fill="#94A3B8" fontSize="10" fontWeight="700" letterSpacing="2" initial={{ opacity: 0 }} whileInView={{ opacity: 1 }} viewport={{ once: true }}>USER EXPERIENCE</motion.text>
            {[{x:100,l:'Dashboard'},{x:250,l:'Operations Center'},{x:430,l:'AI Copilot'},{x:600,l:'PM2 Manager'},{x:760,l:'Knowledge Graph'}].map((n,i) => (
              <motion.g key={n.l} initial={{ opacity: 0, y: 10 }} whileInView={{ opacity: 1, y: 0 }} viewport={{ once: true }} transition={{ delay: i*0.1 }}>
                <rect x={n.x-45} y="46" width="90" height="22" rx="6" fill="rgba(59,130,246,0.1)" stroke="rgba(59,130,246,0.2)" strokeWidth="1" />
                <text x={n.x} y="61" textAnchor="middle" fill="#60A5FA" fontSize="9" fontWeight="600">{n.l}</text>
              </motion.g>
            ))}

            {/* Control Plane */}
            <motion.rect x="20" y="100" width="860" height="80" rx="10" initial={{ opacity: 0 }} whileInView={{ opacity: 1 }} viewport={{ once: true }} transition={{ delay: 0.2 }}
              fill="rgba(139,92,246,0.05)" stroke="rgba(139,92,246,0.2)" strokeWidth="1" />
            <motion.text x="450" y="122" textAnchor="middle" fill="#94A3B8" fontSize="10" fontWeight="700" letterSpacing="2" initial={{ opacity: 0 }} whileInView={{ opacity: 1 }} viewport={{ once: true }}>CONTROL PLANE</motion.text>
            {[{x:100,l:'NCC'},{x:220,l:'NIR Registry'},{x:370,l:'Scheduler'},{x:510,l:'Desired State'},{x:650,l:'Event Bus'},{x:780,l:'AI Engine'}].map((n,i) => (
              <motion.g key={n.l} initial={{ opacity: 0, y: 10 }} whileInView={{ opacity: 1, y: 0 }} viewport={{ once: true }} transition={{ delay: 0.3+i*0.08 }}>
                <rect x={n.x-42} y="140" width="84" height="28" rx="6" fill="rgba(139,92,246,0.1)" stroke="rgba(139,92,246,0.2)" strokeWidth="1" />
                <text x={n.x} y="158" textAnchor="middle" fill="#A78BFA" fontSize="8" fontWeight="600">{n.l}</text>
              </motion.g>
            ))}

            {/* Execution Plane */}
            <motion.rect x="20" y="210" width="860" height="80" rx="10" initial={{ opacity: 0 }} whileInView={{ opacity: 1 }} viewport={{ once: true }} transition={{ delay: 0.4 }}
              fill="rgba(34,197,94,0.05)" stroke="rgba(34,197,94,0.2)" strokeWidth="1" />
            <motion.text x="450" y="232" textAnchor="middle" fill="#94A3B8" fontSize="10" fontWeight="700" letterSpacing="2" initial={{ opacity: 0 }} whileInView={{ opacity: 1 }} viewport={{ once: true }}>EXECUTION PLANE</motion.text>
            {[{x:100,l:'Agent'},{x:220,l:'PM2'},{x:310,l:'IIS'},{x:400,l:'Docker'},{x:510,l:'WireGuard'},{x:640,l:'Proxy'},{x:760,l:'Port Mgr'}].map((n,i) => (
              <motion.g key={n.l} initial={{ opacity: 0, y: 10 }} whileInView={{ opacity: 1, y: 0 }} viewport={{ once: true }} transition={{ delay: 0.5+i*0.08 }}>
                <rect x={n.x-35} y="250" width="70" height="28" rx="6" fill="rgba(34,197,94,0.1)" stroke="rgba(34,197,94,0.2)" strokeWidth="1" />
                <text x={n.x} y="268" textAnchor="middle" fill="#4ADE80" fontSize="8" fontWeight="600">{n.l}</text>
              </motion.g>
            ))}

            {/* Infra Plane */}
            <motion.rect x="20" y="320" width="410" height="65" rx="10" initial={{ opacity: 0 }} whileInView={{ opacity: 1 }} viewport={{ once: true }} transition={{ delay: 0.6 }}
              fill="rgba(6,182,212,0.05)" stroke="rgba(6,182,212,0.2)" strokeWidth="1" />
            <motion.text x="225" y="342" textAnchor="middle" fill="#94A3B8" fontSize="10" fontWeight="700" letterSpacing="2" initial={{ opacity: 0 }} whileInView={{ opacity: 1 }} viewport={{ once: true }}>INFRASTRUCTURE</motion.text>
            {[{x:60,l:'Servers'},{x:170,l:'Network'},{x:280,l:'Storage'},{x:380,l:'Cloud'}].map((n,i) => (
              <motion.g key={n.l} initial={{ opacity: 0, y: 10 }} whileInView={{ opacity: 1, y: 0 }} viewport={{ once: true }} transition={{ delay: 0.7+i*0.08 }}>
                <rect x={n.x-32} y="356" width="64" height="22" rx="6" fill="rgba(6,182,212,0.1)" stroke="rgba(6,182,212,0.2)" strokeWidth="1" />
                <text x={n.x} y="371" textAnchor="middle" fill="#22D3EE" fontSize="8" fontWeight="600">{n.l}</text>
              </motion.g>
            ))}

            {/* AI Plane */}
            <motion.rect x="470" y="320" width="410" height="65" rx="10" initial={{ opacity: 0 }} whileInView={{ opacity: 1 }} viewport={{ once: true }} transition={{ delay: 0.6 }}
              fill="rgba(245,158,11,0.05)" stroke="rgba(245,158,11,0.2)" strokeWidth="1" />
            <motion.text x="675" y="342" textAnchor="middle" fill="#94A3B8" fontSize="10" fontWeight="700" letterSpacing="2" initial={{ opacity: 0 }} whileInView={{ opacity: 1 }} viewport={{ once: true }}>AI PLANE</motion.text>
            {[{x:510,l:'RCA'},{x:610,l:'Predictive'},{x:720,l:'Auto Heal'},{x:830,l:'Knowledge'}].map((n,i) => (
              <motion.g key={n.l} initial={{ opacity: 0, y: 10 }} whileInView={{ opacity: 1, y: 0 }} viewport={{ once: true }} transition={{ delay: 0.7+i*0.08 }}>
                <rect x={n.x-30} y="356" width="60" height="22" rx="6" fill="rgba(245,158,11,0.1)" stroke="rgba(245,158,11,0.2)" strokeWidth="1" />
                <text x={n.x} y="371" textAnchor="middle" fill="#FBBF24" fontSize="8" fontWeight="600">{n.l}</text>
              </motion.g>
            ))}

            {/* Connecting lines between planes */}
            {[0.25,0.5,0.75].map((ratio, i) => (
              <motion.line key={i} x1={100+ratio*800} y1={75} x2={100+ratio*800} y2={100}
                initial={{ pathLength: 0, opacity: 0 }} whileInView={{ pathLength: 1, opacity: 0.3 }}
                viewport={{ once: true }} transition={{ delay: 1+i*0.15, duration: 0.4 }}
                stroke="#3B82F6" strokeWidth="1" strokeDasharray="4,4" />
            ))}
            {[0.2,0.4,0.6,0.8].map((ratio, i) => (
              <motion.line key={'c'+i} x1={100+ratio*800} y1={180} x2={100+ratio*800} y2={210}
                initial={{ pathLength: 0, opacity: 0 }} whileInView={{ pathLength: 1, opacity: 0.3 }}
                viewport={{ once: true }} transition={{ delay: 1.3+i*0.1, duration: 0.4 }}
                stroke="#8B5CF6" strokeWidth="1" strokeDasharray="4,4" />
            ))}
          </svg>
        </div>
      </section>

      {/* ====== INFRASTRUCTURE OBJECTS ====== */}
      <section className="py-32">
        <div className="max-w-6xl mx-auto px-8 text-center">
          <motion.div initial={{ opacity: 0 }} whileInView={{ opacity: 1 }} viewport={{ once: true }} className="mb-16">
            <div className="text-xs font-bold uppercase tracking-[0.3em] text-emerald-400 mb-6">Infrastructure Objects</div>
            <h2 className="text-[clamp(32px,4vw,48px)] font-black tracking-[-2px] mb-4">Every entity is connected</h2>
            <p className="text-gray-500 text-lg max-w-lg mx-auto">Servers, applications, databases, tunnels — all managed as objects in a unified registry with full lifecycle tracking.</p>
          </motion.div>
          <div className="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-5 gap-4">
            {[
              {n:'Server',c:'bg-blue-500/10 border-blue-500/20 text-blue-400',i:'🖥'},
              {n:'Application',c:'bg-emerald-500/10 border-emerald-500/20 text-emerald-400',i:'📱'},
              {n:'PM2 Process',c:'bg-purple-500/10 border-purple-500/20 text-purple-400',i:'📦'},
              {n:'IIS Site',c:'bg-amber-500/10 border-amber-500/20 text-amber-400',i:'🌐'},
              {n:'Docker',c:'bg-cyan-500/10 border-cyan-500/20 text-cyan-400',i:'🐳'},
              {n:'WireGuard',c:'bg-green-500/10 border-green-500/20 text-green-400',i:'🔒'},
              {n:'Port',c:'bg-pink-500/10 border-pink-500/20 text-pink-400',i:'🔌'},
              {n:'SSL Cert',c:'bg-orange-500/10 border-orange-500/20 text-orange-400',i:'🛡'},
              {n:'Database',c:'bg-sky-500/10 border-sky-500/20 text-sky-400',i:'🗄'},
              {n:'Redis',c:'bg-red-500/10 border-red-500/20 text-red-400',i:'⚡'},
              {n:'Tunnel Link',c:'bg-indigo-500/10 border-indigo-500/20 text-indigo-400',i:'🔗'},
              {n:'Deployment',c:'bg-teal-500/10 border-teal-500/20 text-teal-400',i:'🚀'},
              {n:'Traffic Route',c:'bg-rose-500/10 border-rose-500/20 text-rose-400',i:'🛣'},
              {n:'Domain',c:'bg-lime-500/10 border-lime-500/20 text-lime-400',i:'🌍'},
              {n:'Network',c:'bg-violet-500/10 border-violet-500/20 text-violet-400',i:'📡'},
            ].map((obj, i) => (
              <motion.div key={obj.n} initial={{ opacity: 0, y: 20 }} whileInView={{ opacity: 1, y: 0 }} viewport={{ once: true }}
                transition={{ delay: i*0.05 }} whileHover={{ y: -3, scale: 1.03 }}
                className={`${obj.c} border rounded-2xl p-5 text-center transition-all cursor-default`}>
                <div className="text-2xl mb-2">{obj.i}</div>
                <div className="text-sm font-semibold">{obj.n}</div>
              </motion.div>
            ))}
          </div>
        </div>
      </section>

      {/* ====== AUTO-DETECTION FLOW ====== */}
      <section className="py-32 bg-[#0A0E13] overflow-hidden">
        <div className="max-w-6xl mx-auto px-8 text-center">
          <motion.div initial={{ opacity: 0 }} whileInView={{ opacity: 1 }} viewport={{ once: true }} className="mb-16">
            <div className="text-xs font-bold uppercase tracking-[0.3em] text-green-400 mb-6">Auto-Detection</div>
            <h2 className="text-[clamp(32px,4vw,48px)] font-black tracking-[-2px] mb-4">Drop a project. Narad knows what it is.</h2>
            <p className="text-gray-500 text-lg max-w-2xl mx-auto">No configuration needed. Narad scans your project files and instantly detects the runtime, framework, database, and hosting requirements.</p>
          </motion.div>

          <div className="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-6 gap-4 mb-16">
            {[
              { file: 'package.json', runtime: 'Node.js', icon: '📦', color: 'text-green-400', bg: 'bg-green-500/5 border-green-500/20' },
              { file: '.csproj', runtime: '.NET', icon: '🟣', color: 'text-purple-400', bg: 'bg-purple-500/5 border-purple-500/20' },
              { file: 'requirements.txt', runtime: 'Python', icon: '🐍', color: 'text-yellow-400', bg: 'bg-yellow-500/5 border-yellow-500/20' },
              { file: 'pom.xml', runtime: 'Java', icon: '☕', color: 'text-orange-400', bg: 'bg-orange-500/5 border-orange-500/20' },
              { file: 'go.mod', runtime: 'Go', icon: '🔵', color: 'text-cyan-400', bg: 'bg-cyan-500/5 border-cyan-500/20' },
              { file: 'Cargo.toml', runtime: 'Rust', icon: '🦀', color: 'text-amber-400', bg: 'bg-amber-500/5 border-amber-500/20' },
              { file: 'composer.json', runtime: 'PHP', icon: '🐘', color: 'text-indigo-400', bg: 'bg-indigo-500/5 border-indigo-500/20' },
              { file: 'Dockerfile', runtime: 'Docker', icon: '🐳', color: 'text-blue-400', bg: 'bg-blue-500/5 border-blue-500/20' },
              { file: 'vite.config.ts', runtime: 'React Vite', icon: '⚡', color: 'text-pink-400', bg: 'bg-pink-500/5 border-pink-500/20' },
              { file: 'next.config.js', runtime: 'Next.js', icon: '▲', color: 'text-gray-200', bg: 'bg-gray-500/5 border-gray-500/20' },
              { file: 'nuxt.config.ts', runtime: 'Vue.js', icon: '💚', color: 'text-emerald-400', bg: 'bg-emerald-500/5 border-emerald-500/20' },
              { file: 'angular.json', runtime: 'Angular', icon: '🔴', color: 'text-red-400', bg: 'bg-red-500/5 border-red-500/20' },
            ].map((tech, i) => (
              <motion.div key={tech.file} initial={{ opacity: 0, y: 20 }} whileInView={{ opacity: 1, y: 0 }} viewport={{ once: true }}
                transition={{ delay: i*0.06 }} whileHover={{ y: -3, scale: 1.05 }}
                className={`${tech.bg} border rounded-2xl p-5 text-center transition-all cursor-default`}>
                <div className="text-2xl mb-2">{tech.icon}</div>
                <div className={`text-xs font-bold ${tech.color} mb-1`}>{tech.file}</div>
                <div className={`text-sm font-semibold ${tech.color}`}>→ {tech.runtime}</div>
              </motion.div>
            ))}
          </div>

          <div className="flex items-center justify-center gap-4 flex-wrap">
            {['Detect Project','Identify Runtime','Find Framework','Detect Database','Determine Hosting','Auto-Configure','Register with NCC'].map((step, i) => (
              <motion.div key={step} initial={{ opacity: 0, x: 20 }} whileInView={{ opacity: 1, x: 0 }} viewport={{ once: true }} transition={{ delay: i*0.12 }} className="flex items-center gap-2">
                <div className="w-8 h-8 rounded-full bg-gradient-to-br from-green-500 to-emerald-600 flex items-center justify-center text-white font-bold text-xs">{i+1}</div>
                <span className="text-sm text-gray-300 font-medium">{step}</span>
                {i < 6 && <span className="text-gray-600 text-lg">→</span>}
              </motion.div>
            ))}
          </div>
        </div>
      </section>

      {/* ====== TECH MATRIX ====== */}
      <section className="py-32">
        <div className="max-w-6xl mx-auto px-8">
          <motion.div initial={{ opacity: 0 }} whileInView={{ opacity: 1 }} viewport={{ once: true }} className="text-center mb-16">
            <div className="text-xs font-bold uppercase tracking-[0.3em] text-blue-400 mb-6">Enterprise Ready</div>
            <h2 className="text-[clamp(32px,4vw,48px)] font-black tracking-[-2px] mb-4">Every technology. One platform.</h2>
            <p className="text-gray-500 text-lg max-w-2xl mx-auto">Narad supports the entire modern stack — from legacy .NET Framework to bleeding-edge Rust. One agent. One dashboard. Every runtime.</p>
          </motion.div>

          <div className="grid md:grid-cols-2 lg:grid-cols-4 gap-6">
            {[
              { t:'Languages & Frameworks', items: ['C# / .NET Framework','ASP.NET Core (.NET 6–9)','Node.js / Express','React / React Vite','Next.js / Angular','Vue.js / Svelte','Python / Flask / Django','Java / Spring Boot','Go / Gin / Fiber','Rust / Actix','PHP / Laravel','TypeScript / JavaScript'], c:'border-blue-500/20 bg-blue-500/5' },
              { t:'Runtime Managers', items: ['PM2 (Node.js)','IIS (.NET)','Windows Services','systemd (Linux)','Docker / Containerd','Kestrel (ASP.NET)','Gunicorn (Python)','Tomcat (Java)','Kubernetes (future)'], c:'border-purple-500/20 bg-purple-500/5' },
              { t:'Databases & Messaging', items: ['PostgreSQL','MySQL / MariaDB','SQL Server','Redis','MongoDB','Elasticsearch','RabbitMQ','Apache Kafka','NATS','SQLite'], c:'border-green-500/20 bg-green-500/5' },
              { t:'Web & Networking', items: ['IIS / Traefik','HAProxy / Apache','NGINX','Cloudflare Tunnel','WireGuard','SSH Tunnels','FRP','WebSocket','TCP / UDP','HTTP/2 / gRPC'], c:'border-cyan-500/20 bg-cyan-500/5' },
            ].map((col, i) => (
              <motion.div key={col.t} initial={{ opacity: 0, y: 20 }} whileInView={{ opacity: 1, y: 0 }} viewport={{ once: true }}
                transition={{ delay: i*0.15 }} whileHover={{ y: -2 }}
                className={`${col.c} border rounded-2xl p-6 transition-all`}>
                <h3 className="text-white font-bold text-sm mb-4">{col.t}</h3>
                <ul className="space-y-1.5">
                  {col.items.map(item => (
                    <li key={item} className="text-xs text-gray-400 flex items-center gap-2">
                      <span className="w-1 h-1 rounded-full bg-current opacity-40 shrink-0" />{item}
                    </li>
                  ))}
                </ul>
              </motion.div>
            ))}
          </div>

          <motion.div initial={{ opacity: 0 }} whileInView={{ opacity: 1 }} viewport={{ once: true }}
            className="mt-10 text-center grid grid-cols-2 sm:grid-cols-4 gap-3 max-w-3xl mx-auto">
            {[
              { l:'Windows Server', c:'text-blue-400' },{ l:'Ubuntu / Debian', c:'text-orange-400' },
              { l:'RHEL / Rocky Linux', c:'text-red-400' },{ l:'Oracle Linux', c:'text-red-500' },
              { l:'Windows 10/11', c:'text-blue-300' },{ l:'Docker Engine', c:'text-cyan-400' },
              { l:'Kubernetes', c:'text-sky-400' },{ l:'Cloud (AWS/GCP/Azure)', c:'text-amber-400' },
            ].map(os => (
              <motion.div key={os.l} whileHover={{ scale:1.05 }}
                className={`bg-white/[0.02] border border-white/5 rounded-xl px-4 py-3 text-sm font-medium ${os.c} cursor-default`}>{os.l}</motion.div>
            ))}
          </motion.div>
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
