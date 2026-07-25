import React, { useEffect, useRef } from 'react'
import ReactDOM from 'react-dom/client'
import { motion, useScroll, useTransform, AnimatePresence } from 'framer-motion'
import Lenis from 'lenis'
import './index.css'

const fadeUp = { hidden: { opacity: 0, y: 40 }, visible: (i = 0) => ({ opacity: 1, y: 0, transition: { delay: i * 0.1, duration: 0.6, ease: [0.16, 1, 0.3, 1] } }) }
const stagger = { hidden: {}, visible: { transition: { staggerChildren: 0.1 } } }

function App() {
  const { scrollYProgress } = useScroll()
  const heroOpacity = useTransform(scrollYProgress, [0, 0.15], [1, 0])

  useEffect(() => {
    const l = new Lenis({ duration: 1.3, easing: (t: number) => Math.min(1, 1.001 - Math.pow(2, -10 * t)) })
    const raf = (t: number) => { l.raf(t); requestAnimationFrame(raf) }
    requestAnimationFrame(raf)
    return () => l.destroy()
  }, [])

  return (
    <div className="bg-[#05070A] text-white min-h-screen">
      {/* NAV */}
      <nav className="fixed top-0 inset-x-0 z-50 backdrop-blur-xl bg-[#05070A]/80 border-b border-white/5">
        <div className="max-w-6xl mx-auto px-8 h-16 flex items-center justify-between">
          <a href="#" className="flex items-center gap-2.5 font-bold text-lg no-underline text-white">
            <div className="w-8 h-8 rounded-lg bg-gradient-to-br from-blue-500 to-purple-600 flex items-center justify-center text-white font-extrabold text-xs">N</div>Narad
          </a>
          <div className="flex gap-1">
            <a href="#topology" className="text-sm px-3 py-1.5 rounded-lg text-gray-400 hover:text-white transition-colors">Topology</a>
            <a href="#speed" className="text-sm px-3 py-1.5 rounded-lg text-gray-400 hover:text-white transition-colors">Performance</a>
            <a href="#benefits" className="text-sm px-3 py-1.5 rounded-lg text-gray-400 hover:text-white transition-colors">Benefits</a>
            <a href="#install" className="text-sm px-3 py-1.5 rounded-lg bg-blue-500 text-white hover:bg-blue-600 transition-colors">Install</a>
          </div>
        </div>
      </nav>

      {/* HERO */}
      <section className="min-h-screen flex items-center justify-center relative overflow-hidden">
        <motion.div style={{ opacity: heroOpacity }} className="absolute inset-0 pointer-events-none">
          <svg viewBox="0 0 1200 800" className="w-full h-full opacity-10">
            {Array.from({length:30},(_,i)=>({x:Math.random()*1200,y:Math.random()*800,r:Math.random()*3+1})).map((d,i)=>
              <circle key={i} cx={d.x} cy={d.y} r={d.r} fill="#3B82F6"><animate attributeName="opacity" values="0.2;0.8;0.2" dur={`${2+Math.random()*3}s`} repeatCount="indefinite"/></circle>
            )}
            {[[200,400,600,200],[600,200,900,500],[900,500,400,600],[400,600,200,400]].map(([x1,y1,x2,y2],i)=>
              <line key={i} x1={x1} y1={y1} x2={x2} y2={y2} stroke="#3B82F6" strokeWidth="0.5" opacity="0.3"/>
            )}
          </svg>
        </motion.div>
        <div className="text-center relative z-10 px-8">
          <motion.div initial={{ opacity: 0, y: 30 }} animate={{ opacity: 1, y: 0 }} transition={{ duration: 0.6 }}
            className="inline-flex items-center gap-2 px-4 py-1.5 rounded-full bg-blue-500/10 border border-blue-500/20 text-blue-400 text-sm mb-8">
            <span className="w-2 h-2 rounded-full bg-green-500 animate-pulse"/> Open Source · MIT License
          </motion.div>
          <motion.h1 initial={{ opacity: 0, y: 40 }} animate={{ opacity: 1, y: 0 }} transition={{ delay: 0.2, duration: 0.7 }}
            className="text-[clamp(44px,7vw,80px)] font-black tracking-[-3px] leading-[0.95] mb-6">
            The <span className="bg-gradient-to-r from-blue-400 via-purple-400 to-cyan-400 bg-clip-text text-transparent">Infrastructure</span><br/>Operating System
          </motion.h1>
          <motion.p initial={{ opacity: 0 }} animate={{ opacity: 1 }} transition={{ delay: 0.5 }}
            className="text-gray-500 text-lg max-w-xl mx-auto mb-10">
            Connect every server. Manage every process. Deploy every application. One dashboard, one agent, zero open ports.
          </motion.p>
          <motion.div initial={{ opacity: 0, y: 20 }} animate={{ opacity: 1, y: 0 }} transition={{ delay: 0.7 }}
            className="flex gap-4 justify-center flex-wrap">
            <motion.a whileHover={{ scale: 1.03 }} whileTap={{ scale: 0.97 }} href="#install"
              className="px-8 py-3.5 bg-blue-500 hover:bg-blue-600 text-white rounded-xl font-semibold text-sm no-underline transition-colors">Get Started</motion.a>
            <motion.a whileHover={{ scale: 1.03 }} whileTap={{ scale: 0.97 }} href="https://github.com/rohitmore3192/narad"
              className="px-8 py-3.5 bg-white/5 hover:bg-white/10 border border-white/10 text-white rounded-xl font-semibold text-sm no-underline transition-colors">GitHub</motion.a>
          </motion.div>
        </div>
      </section>

      {/* SPEED COMPARISON */}
      <section id="speed" className="py-32">
        <div className="max-w-6xl mx-auto px-8">
          <motion.div variants={fadeUp} initial="hidden" whileInView="visible" viewport={{ once: true }} className="text-center mb-16">
            <div className="text-xs font-bold uppercase tracking-[0.3em] text-green-400 mb-6">Performance</div>
            <h2 className="text-[clamp(32px,5vw,48px)] font-black tracking-[-2px] mb-4">WireGuard speed. Zero overhead.</h2>
            <p className="text-gray-500 text-lg max-w-xl mx-auto">40 microseconds of encryption latency. Line-rate throughput. WireGuard operates at kernel level — invisible to your applications.</p>
          </motion.div>

          <div className="grid grid-cols-2 md:grid-cols-4 gap-4 max-w-3xl mx-auto">
            {[
              {l:'Latency Overhead',v:'+40µs',c:'text-green-400',d:'WireGuard kernel-level encryption adds only 40 microseconds'},
              {l:'Throughput',v:'940 Mbps',c:'text-blue-400',d:'Line rate on 1 Gbps NIC. ChaCha20-Poly1305 optimized for modern CPUs'},
              {l:'Packet Loss',v:'0.001%',c:'text-cyan-400',d:'Auto-reconnect with exponential backoff. Backup tunnel failover in < 5 seconds'},
                {l:'TCP Overhead',v:'0%',c:'text-purple-400',d:'No protocol changes. Applications work transparently through the tunnel.'},
            ].map((m,i) => (
              <motion.div key={m.l} custom={i} variants={fadeUp} initial="hidden" whileInView="visible" viewport={{ once: true }}
                whileHover={{ y: -3 }} className="bg-white/[0.02] border border-white/5 rounded-2xl p-6 text-center transition-all hover:border-white/10">
                <div className={`text-3xl font-extrabold ${m.c} mb-2`}>{m.v}</div>
                <div className="text-sm font-semibold text-white mb-2">{m.l}</div>
                <div className="text-xs text-gray-500 leading-relaxed">{m.d}</div>
              </motion.div>
            ))}
          </div>

          {/* Before/After comparison */}
          <motion.div variants={stagger} initial="hidden" whileInView="visible" viewport={{ once: true }}
            className="grid md:grid-cols-2 gap-6 max-w-3xl mx-auto mt-14">
            <motion.div variants={fadeUp} className="bg-red-500/3 border border-red-500/10 rounded-2xl p-6">
              <div className="text-red-400 font-bold mb-3 text-sm">Without Narad</div>
              <div className="space-y-2 text-sm text-gray-400">
                <div className="flex items-center gap-2"><span className="text-red-400 text-xs">✕</span> Direct IP connections</div>
                <div className="flex items-center gap-2"><span className="text-red-400 text-xs">✕</span> Open firewall ports</div>
                <div className="flex items-center gap-2"><span className="text-red-400 text-xs">✕</span> Manual WireGuard config</div>
                <div className="flex items-center gap-2"><span className="text-red-400 text-xs">✕</span> 10 separate dashboards</div>
                <div className="flex items-center gap-2"><span className="text-red-400 text-xs">✕</span> No tunnel visibility</div>
              </div>
            </motion.div>
            <motion.div variants={fadeUp} className="bg-green-500/3 border border-green-500/10 rounded-2xl p-6">
              <div className="text-green-400 font-bold mb-3 text-sm">With Narad</div>
              <div className="space-y-2 text-sm text-gray-400">
                <div className="flex items-center gap-2"><span className="text-green-400 text-xs">✓</span> Service names, not IPs</div>
                <div className="flex items-center gap-2"><span className="text-green-400 text-xs">✓</span> Zero inbound ports</div>
                <div className="flex items-center gap-2"><span className="text-green-400 text-xs">✓</span> Auto WireGuard mesh</div>
                <div className="flex items-center gap-2"><span className="text-green-400 text-xs">✓</span> One unified dashboard</div>
                <div className="flex items-center gap-2"><span className="text-green-400 text-xs">✓</span> Full tunnel topology map</div>
              </div>
            </motion.div>
          </motion.div>
        </div>
      </section>

      {/* TOPOLOGY DIAGRAM */}
      <section id="topology" className="py-32 bg-[#0A0E13] overflow-hidden">
        <div className="max-w-6xl mx-auto px-8 text-center">
          <motion.div variants={fadeUp} initial="hidden" whileInView="visible" viewport={{ once: true }} className="mb-16">
            <div className="text-xs font-bold uppercase tracking-[0.3em] text-cyan-400 mb-6">Topology</div>
            <h2 className="text-[clamp(32px,5vw,48px)] font-black tracking-[-2px] mb-4">Secure mesh. Zero trust.</h2>
            <p className="text-gray-500 text-lg max-w-xl mx-auto">WireGuard tunnels auto-negotiated between all agents. mTLS 1.3 everywhere. Works across LAN, WAN, and internet — through NAT and firewalls.</p>
          </motion.div>

          <svg viewBox="0 0 900 500" className="w-full max-w-3xl mx-auto">
            {/* NCC Hub */}
            <motion.g initial={{ scale: 0 }} whileInView={{ scale: 1 }} viewport={{ once: true }} transition={{ type: 'spring', duration: 0.8 }}>
              <circle cx="450" cy="40" r="30" fill="rgba(139,92,246,0.15)" stroke="#8B5CF6" strokeWidth="2"/>
              <circle cx="450" cy="40" r="12" fill="#8B5CF6"><animate attributeName="r" values="12;16;12" dur="2s" repeatCount="indefinite"/></circle>
              <text x="450" y="85" textAnchor="middle" fill="#A78BFA" fontSize="13" fontWeight="700">NCC</text>
            </motion.g>

            {/* 4 Agent nodes */}
            {[
              {x:120,y:280,label:'Server 1',apps:'PM2 · Node.js · Express',color:'#3B82F6'},
              {x:780,y:220,label:'Server 2',apps:'IIS · .NET · ASP.NET Core',color:'#F59E0B'},
              {x:150,y:440,label:'Server 3',apps:'Docker · Redis · PostgreSQL',color:'#06B6D4'},
              {x:760,y:420,label:'Server 4',apps:'PM2 · Python · FastAPI',color:'#22C55E'},
            ].map((s,i) => (
              <motion.g key={i} initial={{ opacity: 0, scale: 0 }} whileInView={{ opacity: 1, scale: 1 }} viewport={{ once: true }}
                transition={{ delay: 0.3 + i*0.15, type: 'spring' }}>
                <rect x={s.x-70} y={s.y-30} width="140" height="70" rx="12" fill="rgba(255,255,255,0.02)" stroke={s.color} strokeWidth="1" strokeOpacity="0.3"/>
                <text x={s.x} y={s.y-8} textAnchor="middle" fill="#fff" fontSize="12" fontWeight="700">{s.label}</text>
                <text x={s.x} y={s.y+12} textAnchor="middle" fill="#64748B" fontSize="10">{s.apps}</text>
              </motion.g>
            ))}

            {/* Connection lines with animated packets */}
            {[[450,70,120,250],[450,70,780,190],[450,70,150,410],[450,70,760,390],[120,280,150,440],[780,220,760,420]].map(([x1,y1,x2,y2],i) => (
              <g key={'conn'+i}>
                <motion.line x1={x1} y1={y1} x2={x2} y2={y2} initial={{ pathLength: 0 }} whileInView={{ pathLength: 1 }}
                  viewport={{ once: true }} transition={{ delay: 0.6+i*0.12, duration: 0.6 }} stroke="#3B82F6" strokeWidth="1" opacity="0.2" strokeDasharray="6,4"/>
                <circle r="3" fill={['#3B82F6','#8B5CF6','#06B6D4','#22C55E','#F59E0B','#EC4899'][i]}>
                  <animateMotion dur={`${1.5+Math.random()}s`} repeatCount="indefinite" path={`M${x1},${y1} L${x2},${y2}`}/>
                </circle>
              </g>
            ))}

            {/* Tunnel labels */}
            {[
              {x:280,y:140,t:'WireGuard Tunnel',c:'#22C55E'},{x:600,y:120,t:'mTLS 1.3',c:'#3B82F6'},
              {x:280,y:380,t:'WireGuard + zstd',c:'#06B6D4'},{x:600,y:380,t:'ChaCha20-Poly1305',c:'#F59E0B'},
            ].map((t,i) => (
              <motion.text key={'l'+i} x={t.x} y={t.y} initial={{ opacity: 0 }} whileInView={{ opacity: 1 }} viewport={{ once: true }}
                transition={{ delay: 1+i*0.15 }} textAnchor="middle" fill={t.c} fontSize="11" fontWeight="600">{t.t}</motion.text>
            ))}
          </svg>
        </div>
      </section>

      {/* BENEFITS */}
      <section id="benefits" className="py-32">
        <div className="max-w-6xl mx-auto px-8">
          <motion.div variants={fadeUp} initial="hidden" whileInView="visible" viewport={{ once: true }} className="text-center mb-16">
            <div className="text-xs font-bold uppercase tracking-[0.3em] text-purple-400 mb-6">Benefits</div>
            <h2 className="text-[clamp(32px,5vw,48px)] font-black tracking-[-2px] mb-4">Why teams choose Narad</h2>
          </motion.div>
          <motion.div variants={stagger} initial="hidden" whileInView="visible" viewport={{ once: true }}
            className="grid sm:grid-cols-2 lg:grid-cols-3 gap-5">
            {[
              {t:'Zero Open Ports',d:'Agents connect outbound-only to NCC. No inbound firewall rules. Attack surface reduced to zero.',c:'text-green-400',bg:'bg-green-500/5 border-green-500/20'},
              {t:'Auto-Discovery',d:'Agent auto-detects OS, PM2, IIS, Docker, runtimes. Zero configuration. One command install.',c:'text-blue-400',bg:'bg-blue-500/5 border-blue-500/20'},
              {t:'Encrypted Everywhere',d:'WireGuard + mTLS 1.3 on every connection. ChaCha20-Poly1305. No plaintext anywhere.',c:'text-purple-400',bg:'bg-purple-500/5 border-purple-500/20'},
              {t:'Unified Dashboard',d:'PM2, IIS, Docker, WireGuard, SSL, ports — 37 pages, one interface. No more 10 separate tools.',c:'text-cyan-400',bg:'bg-cyan-500/5 border-cyan-500/20'},
              {t:'Self-Healing',d:'CPU spike → auto-scale. Tunnel down → failover. SSL expiring → auto-renew. PM2 crash → restart. 7 built-in rules.',c:'text-amber-400',bg:'bg-amber-500/5 border-amber-500/20'},
              {t:'AI Copilot',d:'20 AI agents. Ask "Why is Server-4 slow?" — get root cause, recommendations, evidence. Like having a senior SRE.',c:'text-pink-400',bg:'bg-pink-500/5 border-pink-500/20'},
            ].map((b,i) => (
              <motion.div key={b.t} variants={fadeUp} whileHover={{ y: -3 }}
                className={`${b.bg} border rounded-2xl p-7 transition-all hover:shadow-lg`}>
                <h3 className={`text-lg font-bold mb-3 ${b.c}`}>{b.t}</h3>
                <p className="text-gray-400 text-sm leading-relaxed">{b.d}</p>
              </motion.div>
            ))}
          </motion.div>
        </div>
      </section>

      {/* INSTALL */}
      <section id="install" className="py-32 bg-[#0A0E13]">
        <div className="max-w-6xl mx-auto px-8 text-center">
          <motion.div variants={fadeUp} initial="hidden" whileInView="visible" viewport={{ once: true }}>
            <div className="text-xs font-bold uppercase tracking-[0.3em] text-blue-400 mb-6">Get Started</div>
            <h2 className="text-[clamp(32px,5vw,48px)] font-black tracking-[-2px] mb-4">One command. Done.</h2>
            <p className="text-gray-500 text-lg max-w-xl mx-auto mb-12">Docker Compose provisions PostgreSQL, Redis, NATS, NCC. Ready in 60 seconds.</p>
          </motion.div>
          <motion.div variants={fadeUp} initial="hidden" whileInView="visible" viewport={{ once: true }}
            className="bg-[#0F172A] border border-white/5 rounded-2xl p-5 max-w-lg mx-auto text-left font-mono text-sm text-green-400">
            <span className="text-blue-400">$</span> curl -sSL https://narad.pages.dev/install.sh | bash
          </motion.div>
          <p className="text-gray-600 text-sm mt-4">Opens http://localhost:9099 · login: admin@narad.ai / admin123</p>
        </div>
      </section>

      <footer className="py-12 border-t border-white/5 text-center text-sm text-gray-600">
        <a href="https://github.com/rohitmore3192/narad" className="text-gray-500 hover:text-gray-300 mx-3">GitHub</a>
        <p className="mt-3">Narad Engine · Open Source (MIT)</p>
      </footer>
    </div>
  )
}

ReactDOM.createRoot(document.getElementById('root')!).render(<React.StrictMode><App /></React.StrictMode>)
