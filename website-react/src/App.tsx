import { useState, useEffect, useRef, useMemo } from 'react'
import { Routes, Route, Link } from 'react-router-dom'
import { motion, useScroll, useTransform } from 'framer-motion'
import Lenis from 'lenis'

// ═══════════════════════════════════════════════════════
// CINEMATIC UNIVERSE — Canvas particle system
// ═══════════════════════════════════════════════════════
function Universe({ mode = 'chaos' }: { mode?: string }) {
  const canvasRef = useRef<HTMLCanvasElement>(null)
  const particles = useMemo(() => Array.from({length:120}, (_,i)=>({
    x:Math.random()*100,y:Math.random()*100,vx:(Math.random()-.5)*(mode==='chaos'?1:0.2),vy:(Math.random()-.5)*(mode==='chaos'?1:0.2),
    s:Math.random()*2+0.3,h:[210,260,160,30,280,200,40,180,340,20][i%10]
  })),[])

  useEffect(() => {
    const c=canvasRef.current;if(!c)return;const ctx=c.getContext('2d')!;let r:number
    const resize=()=>{c.width=window.innerWidth;c.height=window.innerHeight};resize();window.addEventListener('resize',resize)
    const animate=()=>{
      ctx.fillStyle='rgba(5,7,10,0.15)';ctx.fillRect(0,0,c.width,c.height)
      particles.forEach((p,i)=>{
        p.x+=p.vx;p.y+=p.vy
        if(p.x<0||p.x>100)p.vx*=-1;if(p.y<0||p.y>100)p.vy*=-1
        const px=p.x/100*c.width,py=p.y/100*c.height
        const g=ctx.createRadialGradient(px,py,0,px,py,p.s*4)
        g.addColorStop(0,`hsla(${p.h},80%,65%,0.7)`);g.addColorStop(1,`hsla(${p.h},80%,65%,0)`)
        ctx.beginPath();ctx.arc(px,py,p.s*4,0,Math.PI*2);ctx.fillStyle=g;ctx.fill()
        ctx.beginPath();ctx.arc(px,py,p.s,0,Math.PI*2);ctx.fillStyle=`hsla(${p.h},80%,70%,0.9)`;ctx.fill()
        for(let j=i+1;j<particles.length;j++){
          const p2=particles[j];const dx=(p.x-p2.x)/100*c.width,dy=(p.y-p2.y)/100*c.height
          const d=Math.sqrt(dx*dx+dy*dy)
          if(d<200){
            ctx.beginPath();ctx.moveTo(px,py);ctx.lineTo(p2.x/100*c.width,p2.y/100*c.height)
            ctx.strokeStyle=`hsla(${p.h},60%,50%,${0.15*(1-d/200)})`;ctx.lineWidth=0.3;ctx.stroke()
          }
        }
      })
      r=requestAnimationFrame(animate)
    };animate();return()=>cancelAnimationFrame(r)
  },[particles])
  return <canvas ref={canvasRef} className="fixed inset-0 pointer-events-none z-0"/>
}

// ═══════════════════════════════════════════════════════
// PACKET FLOW — Moving dots along connections
// ═══════════════════════════════════════════════════════
function PacketFlow({ paths, color='#3B82F6' }: { paths: [number,number,number,number][]; color?: string }) {
  return <svg className="absolute inset-0 pointer-events-none z-10" viewBox="0 0 1200 200">
    {paths.map(([x1,y1,x2,y2],i) => (
      <g key={i}>
        <line x1={x1} y1={y1} x2={x2} y2={y2} stroke={color} strokeWidth="1" opacity="0.2"/>
        <circle r="4" fill={color} opacity="0.9">
          <animateMotion dur={`${1.5+Math.random()}s`} repeatCount="indefinite" path={`M${x1},${y1} L${x2},${y2}`}/>
        </circle>
      </g>
    ))}
  </svg>
}

// ═══════════════════════════════════════════════════════
// CINEMATIC SECTION WRAPPER
// ═══════════════════════════════════════════════════════
function CinematicSection({ id, label, title, subtitle, children }: { id:string; label:string; title:React.ReactNode; subtitle:string; children:React.ReactNode }) {
  const ref=useRef(null);const {scrollYProgress}=useScroll({target:ref,offset:['start end','end start']})
  const opacity=useTransform(scrollYProgress,[0,0.2,0.8,1],[0,1,1,0])
  const scale=useTransform(scrollYProgress,[0,0.2,0.8,1],[0.95,1,1,0.95])

  return <motion.section id={id} ref={ref} style={{opacity}} className="min-h-screen flex items-center justify-center relative py-32">
    <motion.div style={{scale}} className="max-w-4xl mx-auto px-8 text-center relative z-20">
      <motion.div initial={{opacity:0,y:20}} whileInView={{opacity:1,y:0}} viewport={{once:true}}
        className="text-xs font-bold uppercase tracking-[0.4em] text-blue-400 mb-8">{label}</motion.div>
      <motion.h2 initial={{opacity:0,y:30}} whileInView={{opacity:1,y:0}} viewport={{once:true}} transition={{delay:0.1}}
        className="text-[clamp(36px,6vw,64px)] font-black tracking-[-2px] leading-[1.05] mb-6">{title}</motion.h2>
      <motion.p initial={{opacity:0}} whileInView={{opacity:1}} viewport={{once:true}} transition={{delay:0.2}}
        className="text-gray-500 text-lg max-w-xl mx-auto mb-12">{subtitle}</motion.p>
      {children}
    </motion.div>
  </motion.section>
}

// ═══════════════════════════════════════════════════════
// MAIN LANDING PAGE — 10 Cinematic Worlds
// ═══════════════════════════════════════════════════════
function LandingPage() {
  useEffect(()=>{const l=new Lenis({duration:1.5,easing:t=>Math.min(1,1.001-Math.pow(2,-10*t))});const raf=(t:number)=>{l.raf(t);requestAnimationFrame(raf)};requestAnimationFrame(raf);return()=>l.destroy()},[])

  return <div className="bg-[#05070A] text-white min-h-screen">
    <Universe mode="chaos"/>

    <nav className="fixed top-0 inset-x-0 z-50 backdrop-blur-xl bg-[#05070A]/80 border-b border-white/5">
      <div className="max-w-6xl mx-auto px-8 h-16 flex items-center justify-between">
        <Link to="/" className="flex items-center gap-2.5 font-bold text-lg text-white no-underline">
          <div className="w-8 h-8 rounded-lg bg-gradient-to-br from-blue-500 to-purple-600 flex items-center justify-center text-white font-extrabold text-xs">N</div>Narad
        </Link>
        <div className="flex items-center gap-1">{['Guide','GitHub'].map(l=><Link key={l} to={l==='GitHub'?'':`/${l.toLowerCase()}`} className="text-sm px-3 py-1.5 rounded-lg text-gray-400 hover:text-white transition-colors">{l}</Link>)}<a href="https://github.com/rohitmore3192/narad" className="text-sm px-3 py-1.5 rounded-lg text-gray-400 hover:text-white transition-colors">GitHub</a></div>
      </div>
    </nav>

    {/* 1. VOID — The Beginning */}
    <section className="min-h-screen flex items-center justify-center relative overflow-hidden">
      <div className="absolute inset-0 bg-gradient-to-b from-transparent via-[#05070A]/50 to-[#05070A] pointer-events-none z-10"/>
      <motion.div initial={{opacity:0}} animate={{opacity:1}} transition={{delay:0.5,duration:1.5}} className="text-center relative z-20">
        <motion.div initial={{scale:0}} animate={{scale:1}} transition={{delay:0.8,type:'spring',stiffness:200}}
          className="w-4 h-4 rounded-full bg-blue-500 mx-auto mb-12 shadow-[0_0_40px_rgba(59,130,246,0.5)]"/>
        <motion.h1 initial={{opacity:0,y:40}} animate={{opacity:1,y:0}} transition={{delay:1.2,duration:1}}
          className="text-[clamp(48px,8vw,96px)] font-black tracking-[-4px] leading-[0.9] mb-6">
          <span className="bg-gradient-to-r from-blue-400 via-purple-400 to-cyan-400 bg-clip-text text-transparent">NARAD</span>
        </motion.h1>
        <motion.p initial={{opacity:0}} animate={{opacity:1}} transition={{delay:1.8,duration:1}}
          className="text-gray-500 text-xl tracking-[0.3em] uppercase">Infrastructure Operating System</motion.p>
        <motion.div initial={{opacity:0}} animate={{opacity:1}} transition={{delay:2.5}}
          className="absolute bottom-10 left-1/2 -translate-x-1/2 text-gray-700 text-sm animate-bounce">↓ Scroll to begin ↓</motion.div>
      </motion.div>
    </section>

    {/* 2. CHAOS */}
    <CinematicSection id="chaos" label="Chapter 1" title={<>Infrastructure<br/><span className="text-red-400">Chaos</span></>}
      subtitle="Ten tools. Five dashboards. Zero visibility. Your servers, PM2, IIS, Docker, and tunnels are scattered across disconnected tools.">
      <div className="grid grid-cols-3 md:grid-cols-5 gap-3 max-w-2xl mx-auto">
        {['PM2 Dashboard','IIS Manager','Docker CLI','WireGuard Config','Prometheus','Grafana','Log Viewer','SSL Renewal','Backup Script','Spreadsheet'].map((t,i)=>
          <motion.div key={t} initial={{opacity:0,y:20}} whileInView={{opacity:1,y:0}} viewport={{once:true}} transition={{delay:i*0.08}}
            className="bg-red-500/5 border border-red-500/10 rounded-xl px-4 py-3 text-xs text-red-400 font-medium text-center cursor-default">{t}</motion.div>
        )}
      </div>
    </CinematicSection>

    {/* 3. DISCOVERY */}
    <CinematicSection id="discovery" label="Chapter 2" title={<>One Agent.<br/><span className="text-blue-400">Discovers Everything.</span></>}
      subtitle="Install Narad Agent on any server. It auto-detects your OS, every process, every runtime, every port. No configuration.">
      <div className="bg-[#0F172A] border border-white/5 rounded-2xl p-6 text-left font-mono text-sm max-w-md mx-auto space-y-1.5">
        {[
          {c:'text-gray-500',t:'$ narad-agent --setup'},
          {c:'text-green-400',t:'✓ Detected: Ubuntu 24.04 | 8 cores | 32 GB RAM'},
          {c:'text-blue-400',t:'✓ Found: PM2 (4 processes), Docker (3 containers)'},
          {c:'text-purple-400',t:'✓ Found: Node.js 22, .NET 8, Python 3.12'},
          {c:'text-cyan-400',t:'✓ Found: PostgreSQL 16, Redis 7, NATS 2'},
          {c:'text-amber-400',t:'✓ Ports: 3000, 5001, 5432, 6379, 4222'},
          {c:'text-green-400',t:'✓ Registered with NCC. Agent running.'},
        ].map((l,i)=>(
          <motion.div key={i} initial={{opacity:0,x:-10}} whileInView={{opacity:1,x:0}} viewport={{once:true}} transition={{delay:i*0.15}} className={l.c}>{l.t}</motion.div>
        ))}
      </div>
    </CinematicSection>

    {/* 4. CONNECTION */}
    <CinematicSection id="connection" label="Chapter 3" title={<>Zero Trust.<br/><span className="text-green-400">Instant Mesh.</span></>}
      subtitle="WireGuard tunnels auto-negotiated between all agents. Encrypted with ChaCha20-Poly1305. No firewall ports opened. Works across LAN, WAN, and internet.">
      <div className="relative h-48 max-w-2xl mx-auto">
        <svg viewBox="0 0 800 150" className="w-full h-full">
          {[[200,75,400,30],[200,75,400,120],[600,75,400,30],[600,75,400,120],[200,75,600,75]].map(([x1,y1,x2,y2],i)=>
            <g key={i}>
              <motion.line x1={x1} y1={y1} x2={x2} y2={y2} initial={{pathLength:0}} whileInView={{pathLength:1}} viewport={{once:true}}
                transition={{delay:i*0.2,duration:0.8}} stroke="#22C55E" strokeWidth="2" opacity="0.6"/>
              <circle r="4" fill="#22C55E"><animateMotion dur="2s" repeatCount="indefinite" path={`M${x1},${y1} L${x2},${y2}`}/></circle>
            </g>
          )}
          {[['AIQ-4',200,75,'#3B82F6'],['AIQ-6',600,75,'#8B5CF6'],['AIQ-18',400,30,'#06B6D4'],['AIQ-20',400,120,'#F59E0B']].map(([n,x,y,c])=>
            <g key={n as string}>
              <motion.circle cx={x as number} cy={y as number} r="12" initial={{scale:0}} whileInView={{scale:1}} viewport={{once:true}} fill={c as string} opacity="0.3"/>
              <motion.circle cx={x as number} cy={y as number} r="6" initial={{scale:0}} whileInView={{scale:1}} viewport={{once:true}} fill={c as string}/>
              <text x={x as number} y={(y as number)+30} textAnchor="middle" fill="#94A3B8" fontSize="12" fontWeight="600">{n as string}</text>
            </g>
          )}
          <motion.circle cx="400" cy="75" r="8" initial={{scale:0}} whileInView={{scale:1}} viewport={{once:true}} fill="#A78BFA">
            <animate attributeName="r" values="8;14;8" dur="2s" repeatCount="indefinite"/>
          </motion.circle>
          <text x="400" y="105" textAnchor="middle" fill="#A78BFA" fontSize="11" fontWeight="700">NCC</text>
        </svg>
      </div>
    </CinematicSection>

    {/* 5. CONTROL */}
    <CinematicSection id="control" label="Chapter 4" title={<>One Dashboard.<br/><span className="text-purple-400">Complete Control.</span></>}
      subtitle="36 pages. Every server, process, tunnel, and deployment. PM2, IIS, Docker — unified interface. One click to deploy, restart, or rollback.">
      <div className="grid grid-cols-2 sm:grid-cols-4 gap-3 max-w-2xl mx-auto">
        {['Dashboard','PM2 Manager','Server List','Tunnel Map','AI Copilot','Automation','Knowledge Graph','Operations Center'].map((p,i)=>
          <motion.div key={p} initial={{opacity:0,scale:0.9}} whileInView={{opacity:1,scale:1}} viewport={{once:true}} transition={{delay:i*0.08}} whileHover={{scale:1.05,y:-2}}
            className="bg-white/[0.02] border border-white/5 rounded-xl px-4 py-3 text-sm text-gray-300 font-medium text-center cursor-default hover:border-purple-500/30 transition-colors">{p}</motion.div>
        )}
      </div>
    </CinematicSection>

    {/* 6. AUTOMATION */}
    <CinematicSection id="automation" label="Chapter 5" title={<>Self-Healing.<br/><span className="text-amber-400">Autonomous.</span></>}
      subtitle="7 built-in rules. CPU spikes? Auto-scale. Tunnel down? Failover. SSL expiring? Auto-renew. PM2 crash? Restart. Infrastructure manages itself.">
      <div className="overflow-x-auto max-w-2xl mx-auto">
        <table className="w-full text-sm"><thead><tr className="border-b border-white/10 text-left text-gray-400 text-xs uppercase tracking-wider">
          <th className="py-3 px-4">Trigger</th><th className="py-3 px-4">Action</th><th className="py-3 px-4">Status</th></tr></thead><tbody>
          {[['CPU > 90%','Scale PM2 → Notify','🟢 Active'],['RAM > 85%','Notify → Restart → Notify','🟢 Active'],['Disk > 85%','Rotate logs → Notify','🟢 Active'],['Tunnel Failed','Reconnect → Failover','🟢 Active'],['SSL Expiring','Auto-renew → Notify','🟢 Active'],['PM2 Crashed','Auto-restart → Notify','🟢 Active']].map((r,i)=>
            <motion.tr key={i} initial={{opacity:0,x:-10}} whileInView={{opacity:1,x:0}} viewport={{once:true}} transition={{delay:i*0.1}}
              className="border-b border-white/5"><td className="py-3 px-4 text-gray-300">{r[0]}</td><td className="py-3 px-4 text-gray-400">{r[1]}</td><td className="py-3 px-4">{r[2]}</td></motion.tr>
          )}</tbody></table>
      </div>
    </CinematicSection>

    {/* 7. INTELLIGENCE — JARVIS */}
    <CinematicSection id="intelligence" label="Chapter 6" title={<>AI <span className="text-purple-400">Copilot</span></>}
      subtitle="20 specialized AI agents. Natural language. Root cause analysis. Predictions. Recommendations. Like having a senior SRE on your team.">
      <div className="bg-[#0F172A] border border-purple-500/20 rounded-2xl p-6 text-left max-w-md mx-auto shadow-[0_0_40px_rgba(139,92,246,0.1)]">
        <div className="flex items-center gap-2 mb-4 pb-3 border-b border-white/5">
          <div className="w-2.5 h-2.5 rounded-full bg-red-500"/><div className="w-2.5 h-2.5 rounded-full bg-yellow-500"/><div className="w-2.5 h-2.5 rounded-full bg-green-500"/>
          <span className="text-[10px] text-gray-500 ml-1 font-mono">Narad AI Copilot v1.0</span></div>
        <div className="space-y-2 font-mono text-sm">
          {[
            {c:'text-gray-400', t:'> analyze server-4 --diagnose', d:0},
            {c:'text-purple-400', t:'▸ 3 agents analyzing...', d:0.6},
            {c:'text-blue-400', t:'▸ Infrastructure Agent: CPU at 92%', d:0.3},
            {c:'text-cyan-400', t:'▸ Network Agent: Tunnel latency normal', d:0.3},
            {c:'text-green-400', t:'▸ Monitor Agent: Spike at 14:32 UTC', d:0.3},
            {c:'text-amber-400', t:'▸ Correlated: deployment v2.3.7 at 14:30', d:0.3},
            {c:'text-green-400', t:'', d:0.1},
            {c:'text-green-400', t:'✓ Root Cause: Redis connection pool exhaustion', d:0.8},
            {c:'text-green-400', t:'✓ Recommendation: Rollback to v2.3.6', d:0.3},
            {c:'text-gray-500', t:'✓ Estimated fix time: 45 seconds', d:0.3},
          ].map((l,i)=>(
            <motion.div key={i} initial={{opacity:0,x:-10}} whileInView={{opacity:1,x:0}} viewport={{once:true}} transition={{delay:0.5+l.d}} className={l.c}>{l.t||'\u00A0'}</motion.div>
          ))}
        </div>
      </div>
    </CinematicSection>

    {/* 8. PREDICTION */}
    <CinematicSection id="prediction" label="Chapter 7" title={<>See the Future.<br/><span className="text-cyan-400">Predict & Prevent.</span></>}
      subtitle="30-day capacity forecasting. Anomaly detection. Memory leak analysis. Know what will break before it breaks.">
      <div className="grid grid-cols-2 sm:grid-cols-4 gap-4 max-w-2xl mx-auto">
        {[{l:'CPU Forecast',v:'78% in 30d',c:'text-blue-400',s:'stable'},{l:'RAM Forecast',v:'85% in 22d',c:'text-amber-400',s:'increasing'},{l:'Disk Forecast',v:'Full in 14d',c:'text-red-400',s:'critical'},{l:'Network',v:'Adequate',c:'text-green-400',s:'stable'}].map((m,i)=>
          <motion.div key={m.l} initial={{opacity:0,y:20}} whileInView={{opacity:1,y:0}} viewport={{once:true}} transition={{delay:i*0.12}} whileHover={{y:-2}}
            className="bg-white/[0.02] border border-white/5 rounded-2xl p-5 text-center">
            <div className={`text-2xl font-extrabold ${m.c} mb-1`}>{m.v}</div>
            <div className="text-xs text-gray-400">{m.l}</div>
            <div className="text-[10px] text-gray-600 mt-1 capitalize">{m.s}</div>
          </motion.div>
        )}
      </div>
    </CinematicSection>

    {/* 9. SELF-HEALING */}
    <CinematicSection id="healing" label="Chapter 8" title={<>Autonomous.<br/><span className="text-green-400">Self-Healing.</span></>}
      subtitle="Crash detected → Auto-restart. Disk full → Rotate logs. Tunnel broken → Failover to backup. Zero human intervention.">
      <div className="relative max-w-2xl mx-auto">
        <svg viewBox="0 0 800 80" className="w-full">
          <motion.line x1="50" y1="40" x2="750" y2="40" initial={{pathLength:0}} whileInView={{pathLength:1}} viewport={{once:true}} transition={{duration:1.5}} stroke="#22C55E" strokeWidth="1" strokeDasharray="4,4" opacity="0.3"/>
          {[50,175,300,425,550,675].map((x,i)=>
            <motion.g key={i} initial={{opacity:0,y:10}} whileInView={{opacity:1,y:0}} viewport={{once:true}} transition={{delay:i*0.2}}>
              <circle cx={x} cy="40" r="12" fill="#22C55E" opacity="0.2"><animate attributeName="r" values="12;16;12" dur="2s" repeatCount="indefinite"/></circle>
              <circle cx={x} cy="40" r="5" fill="#22C55E"/>
              <text x={x} y="70" textAnchor="middle" fill="#94A3B8" fontSize="10" fontWeight="600">{[ 'Crash','Detect','Restart','Verify','Notify','Report'][i]}</text>
            </motion.g>
          )}
          {[[50,175],[175,300],[300,425],[425,550],[550,675]].map(([x1,x2],i)=>
            <circle key={'p'+i} r="3" fill="#4ADE80">
              <animateMotion dur="1.5s" begin={`${i*0.2}s`} repeatCount="indefinite" path={`M${x1+15},40 L${x2-15},40`}/>
            </circle>
          )}
        </svg>
      </div>
    </CinematicSection>

    {/* 10. ENTERPRISE — Full tech matrix + install */}
    <CinematicSection id="enterprise" label="Chapter 9" title={<>Enterprise<br/><span className="text-blue-400">Scale.</span></>}
      subtitle="From 5 servers to 10,000. Every technology. Every cloud. One platform. Narad becomes the operating system of your infrastructure.">
      <div className="grid grid-cols-2 sm:grid-cols-4 gap-3 max-w-2xl mx-auto mb-12">
        {[
          {t:'Languages',i:'🖥',items:'C# .NET Node React Vue Python Java Go Rust PHP TS'},
          {t:'Hosting',i:'📦',items:'PM2 IIS Docker systemd Kestrel Gunicorn Tomcat K8s'},
          {t:'Databases',i:'🗄',items:'PostgreSQL MySQL SQL Server Redis MongoDB Kafka NATS'},
          {t:'Security',i:'🛡',items:'WireGuard SSH Cloudflare mTLS JWT RBAC SSL/TLS'},
        ].map((col,i)=>(
          <motion.div key={col.t} initial={{opacity:0,y:20}} whileInView={{opacity:1,y:0}} viewport={{once:true}} transition={{delay:i*0.15}}
            className="bg-white/[0.02] border border-white/5 rounded-2xl p-5 text-left">
            <div className="text-lg mb-2">{col.i}</div>
            <h4 className="text-white font-bold text-sm mb-2">{col.t}</h4>
            <p className="text-gray-500 text-[11px] leading-relaxed">{col.items}</p>
          </motion.div>
        ))}
      </div>
      <motion.a href="#" initial={{opacity:0}} whileInView={{opacity:1}} viewport={{once:true}} whileHover={{scale:1.03}} whileTap={{scale:0.97}}
        className="inline-flex px-8 py-4 bg-gradient-to-r from-blue-500 to-purple-600 text-white rounded-xl font-bold text-lg no-underline hover:shadow-lg hover:shadow-purple-500/25 transition-all">
        Get Started — One Command
      </motion.a>
      <p className="text-gray-600 text-xs mt-4">$ curl -sSL https://narad.pages.dev/install.sh | bash</p>
    </CinematicSection>

    <footer className="py-12 border-t border-white/5 text-center text-sm text-gray-600">
      <Link to="/guide" className="text-gray-500 hover:text-gray-300 mx-3">Guide</Link>
      <a href="https://github.com/rohitmore3192/narad" className="text-gray-500 hover:text-gray-300 mx-3">GitHub</a>
      <p className="mt-3">Narad Engine — Open Source (MIT)</p>
    </footer>
  </div>
}

// ═══════════════════════════════════════════════════════
// GUIDE PAGE — Comprehensive Documentation
// ═══════════════════════════════════════════════════════
function GuidePage() {
  return <div className="min-h-screen bg-[#05070A] text-white">
    <nav className="fixed top-0 inset-x-0 z-50 backdrop-blur-xl bg-[#05070A]/80 border-b border-white/5">
      <div className="max-w-6xl mx-auto px-8 h-16 flex items-center justify-between">
        <Link to="/" className="flex items-center gap-2.5 font-bold text-lg text-white no-underline"><div className="w-8 h-8 rounded-lg bg-gradient-to-br from-blue-500 to-purple-600 flex items-center justify-center text-white font-extrabold text-xs">N</div>Narad</Link>
        <div className="flex items-center gap-2"><Link to="/" className="text-sm px-3 py-1.5 rounded-lg text-gray-400 hover:text-white">Home</Link><a href="https://github.com/rohitmore3192/narad" className="text-sm px-3 py-1.5 rounded-lg text-gray-400 hover:text-white">GitHub</a></div>
      </div>
    </nav>
    <div className="pt-24 pb-20 max-w-4xl mx-auto px-8 space-y-16 text-gray-300">
      <div><h1 className="text-4xl font-black tracking-[-1px] text-white mb-4">User Guide</h1><p className="text-gray-400 text-lg">Everything you need from zero to managing infrastructure.</p></div>
      {[
        {t:'Quick Start',c:<ol className="list-decimal pl-6 space-y-2"><li>Run:<code className="text-green-400 ml-2 text-sm">curl -sSL https://narad.pages.dev/install.sh | bash</code></li><li>Open http://localhost:9099</li><li>Login: admin@narad.ai / admin123</li><li>Change password in Settings</li><li>Install Agent → copy command → run on each server</li></ol>},
        {t:'Agent Install',c:<><p className="mb-4">Agent auto-detects OS, processes, and runtimes.</p><div className="bg-[#0F172A] border border-white/5 rounded-xl p-4 font-mono text-sm text-green-400">$ curl -sSL http://YOUR_NCC_IP:9099/api/v1/agent/install.sh | bash</div></>},
        {t:'Automation Rules',c:<table className="w-full text-sm"><thead><tr className="border-b border-white/10 text-left text-white"><th className="py-2">Rule</th><th className="py-2">Trigger</th><th className="py-2">Action</th></tr></thead><tbody>{[['CPU Spike','CPU > 90%','Scale PM2 → Notify'],['Memory Leak','RAM > 85%','Notify → Restart'],['Disk Low','Disk > 85%','Rotate logs'],['Tunnel Down','Failed','Reconnect → Failover'],['SSL Expiring','< 7 days','Auto-renew → Notify'],['PM2 Crash','Crashed','Auto-restart → Notify']].map((r,i)=><tr key={i} className="border-b border-white/5"><td className="py-2">{r[0]}</td><td className="py-2 text-gray-400">{r[1]}</td><td className="py-2 text-gray-400">{r[2]}</td></tr>)}</tbody></table>},
        {t:'MCP Integration',c:<><p className="mb-4">34 tools for AI coding assistants.</p><div className="bg-[#0F172A] border border-white/5 rounded-xl p-4 font-mono text-xs text-gray-300">{`{"mcpServers":{"narad":{"command":"narad-mcp","env":{"NARAD_NCC_URL":"http://localhost:9099"}}}}`}</div><p className="mt-2 text-sm text-gray-500">Supports: Claude Code, OpenCode, Cursor, Windsurf, Antigravity, Codex, VS Code, Continue</p></>},
        {t:'Ports',c:<table className="w-full text-sm"><thead><tr className="border-b border-white/10 text-left text-white"><th className="py-2">Service</th><th className="py-2">Port</th></tr></thead><tbody>{[['NCC Dashboard','9099'],['NCC gRPC','8443'],['PostgreSQL','5432'],['Redis','6379'],['NATS','4222'],['Prometheus','9090'],['Grafana','3000'],['Agent Proxy','9000'],['WireGuard','51820']].map((r,i)=><tr key={i} className="border-b border-white/5"><td className="py-2">{r[0]}</td><td className="py-2 text-gray-400 font-mono">{r[1]}</td></tr>)}</tbody></table>},
      ].map((s,i)=><motion.div key={i} initial={{opacity:0,y:20}} whileInView={{opacity:1,y:0}} viewport={{once:true}}><h2 className="text-2xl font-extrabold text-white mb-4">{s.t}</h2>{s.c}</motion.div>)}
    </div>
  </div>
}

export default function App() {
  return <Routes>
    <Route path="/" element={<LandingPage/>}/>
    <Route path="/guide" element={<GuidePage/>}/>
  </Routes>
}
