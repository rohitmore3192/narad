import { useState } from 'react'
import { motion } from 'framer-motion'
import { Search, AlertTriangle, ChevronDown, CheckCircle } from 'lucide-react'

const errors = [
  {
    code: 'ERR-AGENT-001', name: 'Agent Offline / Unreachable', severity: 'High',
    symptoms: 'Server shows as Offline in dashboard. No heartbeat received for > 10 seconds.',
    causes: ['Agent process stopped or crashed', 'Network firewall blocking port 8443', 'TLS certificate expired or invalid', 'NCC unreachable or down'],
    detection: 'Check agent status: systemctl status narad-agent. Check logs: tail -f /var/log/narad/agent.log. Verify network: telnet ncc-host 8443.',
    resolution: ['1. Restart agent: systemctl restart narad-agent', '2. Verify NCC connectivity: curl https://ncc:8443/health', '3. Check certificate expiry: openssl x509 -in /etc/narad/agent.crt -noout -dates', '4. If certificate expired, regenerate: narad-agent --renew-cert'],
    prevention: 'Enable agent auto-restart via systemd. Monitor certificate expiry. Set up alert for heartbeat timeout.',
    relatedLogs: 'agent.log: "connection refused", "TLS handshake failed", "certificate expired"',
  },
  {
    code: 'ERR-TUN-001', name: 'Tunnel Connection Failed', severity: 'High',
    symptoms: 'Tunnel status shows as "establishing" or "degraded". Services cannot communicate between affected agents.',
    causes: ['Peer agent offline', 'Firewall blocking agent-to-agent port range (10000-11000)', 'Certificate mismatch between agents', 'Network latency exceeding tunnel timeout'],
    detection: 'Check both agents are online. Verify port range accessibility: nc -zv peer-agent 10000. Check tunnel logs in NCC.',
    resolution: ['1. Verify both agents online', '2. Check firewall rules for port range 10000-11000', '3. Regenerate agent certificates if mismatched', '4. NCC will auto-retry tunnel establishment with exponential backoff'],
    prevention: 'Configure backup tunnels for critical paths. Enable auto-reconnect. Monitor tunnel health via dashboard.',
    relatedLogs: 'tunnel: "handshake timeout", "cert validation failed", "peer unreachable"',
  },
  {
    code: 'ERR-CERT-001', name: 'Certificate Expiring / Expired', severity: 'Critical',
    symptoms: 'Warning alert 30 days before expiry. Critical alert 7 days before. All mTLS connections fail after expiry.',
    causes: ['Auto-renewal disabled', 'Vault PKI unreachable', 'Manual certificate not renewed'],
    detection: 'Security dashboard shows expiring certificates. Check: openssl x509 -in cert.pem -noout -dates',
    resolution: ['1. Enable Vault PKI auto-renewal', '2. Manual renew: vault write pki/narad/issue/agent ...', '3. Deploy renewed certificate to all agents', '4. Verify with: curl --cert agent.crt --key agent.key https://ncc:8443/health'],
    prevention: 'Enable Vault auto-renewal. Set alert at 30 days. Monitor certificate inventory weekly.',
    relatedLogs: 'security: "certificate expiring in X days", "TLS handshake failed: certificate expired"',
  },
  {
    code: 'ERR-DB-001', name: 'Database Connection Pool Exhausted', severity: 'Medium',
    symptoms: 'Intermittent 500 errors on API endpoints. Dashboard shows stale data. "too many connections" in logs.',
    causes: ['max_open_conns too low for load', 'Connection leak — connections not returned to pool', 'Long-running queries blocking connections'],
    detection: 'Check PostgreSQL: SELECT count(*) FROM pg_stat_activity; Monitor narad_db_connections metric in Prometheus.',
    resolution: ['1. Increase max_open_conns from 25 to 40', '2. Check for connection leaks in application code', '3. Set statement_timeout to prevent long-running queries', '4. Add connection pool monitoring alerts'],
    prevention: 'Monitor connection pool utilization. Set alerts at 80% utilization. Regular query performance review.',
    relatedLogs: 'database: "too many clients", "connection pool exhausted", "timeout waiting for connection"',
  },
  {
    code: 'ERR-AUTH-001', name: 'Account Locked After Failed Attempts', severity: 'Low',
    symptoms: 'User cannot login. Error: "account locked due to too many failed attempts".',
    causes: ['5 consecutive failed login attempts within the lockout window', 'Forgotten password', 'Brute force attack attempt'],
    detection: 'Check users table: SELECT email, failed_login_attempts, locked_until FROM users WHERE email = $1',
    resolution: ['1. Wait 30 minutes for auto-unlock', '2. Admin can unlock: POST /api/v1/users/{id}/activate', '3. Reset password if forgotten', '4. Check audit logs for suspicious IPs'],
    prevention: 'Use password manager. Enable MFA. Monitor failed login metrics.',
    relatedLogs: 'auth: "account locked", "failed login attempt X of 5"',
  },
]

export function TroubleshootingPage() {
  const [search, setSearch] = useState('')
  const [expanded, setExpanded] = useState<Record<string, boolean>>({})

  const toggle = (key: string) => setExpanded(prev => ({ ...prev, [key]: !prev[key] }))
  const filtered = search ? errors.filter(e => e.name.toLowerCase().includes(search.toLowerCase()) || e.code.toLowerCase().includes(search.toLowerCase()) || e.symptoms.toLowerCase().includes(search.toLowerCase())) : errors

  return (
    <div className="max-w-5xl mx-auto">
      <motion.div initial={{ opacity: 0, y: -10 }} animate={{ opacity: 1, y: 0 }} className="mb-6">
        <h1 className="text-2xl font-bold text-white flex items-center gap-2"><AlertTriangle size={22} className="text-yellow-400" />Troubleshooting Guide</h1>
        <p className="text-gray-400 text-sm mt-1">Error resolution guides with symptoms, root causes, and step-by-step fixes</p>
      </motion.div>
      <div className="relative mb-6">
        <Search size={16} className="absolute left-4 top-1/2 -translate-y-1/2 text-gray-500" />
        <input value={search} onChange={e => setSearch(e.target.value)} placeholder="Search errors... (e.g., tunnel, certificate, agent offline)" className="w-full pl-11 pr-4 py-3 bg-gray-900/80 border border-gray-800 rounded-2xl text-white text-sm placeholder-gray-500 focus:outline-none focus:border-yellow-500 transition-all" />
      </div>
      <div className="space-y-4">
        {filtered.map((err, i) => {
          const sevColors: Record<string, string> = { Critical: 'border-red-500', High: 'border-orange-500', Medium: 'border-yellow-500', Low: 'border-blue-500' }
          return (
            <motion.div key={err.code} initial={{ opacity: 0, y: 10 }} animate={{ opacity: 1, y: 0 }} transition={{ delay: i * 0.05 }} className={`bg-gray-900/80 border ${sevColors[err.severity] || 'border-gray-800'} border-l-4 rounded-2xl overflow-hidden`}>
              <button onClick={() => toggle(err.code)} className="w-full text-left px-5 py-4 flex items-center justify-between hover:bg-gray-800/30 transition-all">
                <div className="flex items-center gap-3">
                  <AlertTriangle size={18} className={err.severity === 'Critical' ? 'text-red-400' : err.severity === 'High' ? 'text-orange-400' : 'text-yellow-400'} />
                  <div>
                    <div className="text-white font-medium text-sm">{err.name}</div>
                    <div className="flex items-center gap-2 mt-0.5">
                      <span className="text-[10px] font-mono text-gray-500">{err.code}</span>
                      <span className={`text-[10px] px-1.5 py-0.5 rounded ${err.severity === 'Critical' ? 'bg-red-500/10 text-red-400' : err.severity === 'High' ? 'bg-orange-500/10 text-orange-400' : 'bg-yellow-500/10 text-yellow-400'}`}>{err.severity}</span>
                    </div>
                  </div>
                </div>
                <motion.div animate={{ rotate: expanded[err.code] ? 180 : 0 }}><ChevronDown size={16} className="text-gray-500" /></motion.div>
              </button>
              {expanded[err.code] && (
                <motion.div initial={{ height: 0 }} animate={{ height: 'auto' }} className="overflow-hidden">
                  <div className="px-5 pb-5 space-y-4">
                    <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                      <div>
                        <div className="text-[10px] text-gray-500 uppercase tracking-wider mb-1">Symptoms</div>
                        <p className="text-gray-300 text-xs">{err.symptoms}</p>
                      </div>
                      <div>
                        <div className="text-[10px] text-gray-500 uppercase tracking-wider mb-1">Possible Causes</div>
                        <ul className="space-y-1">{err.causes.map((c, j) => <li key={j} className="text-gray-300 text-xs flex items-start gap-1.5"><span className="text-red-400 mt-0.5">•</span>{c}</li>)}</ul>
                      </div>
                    </div>
                    <div>
                      <div className="text-[10px] text-gray-500 uppercase tracking-wider mb-1">Detection</div>
                      <p className="text-gray-300 text-xs">{err.detection}</p>
                    </div>
                    <div>
                      <div className="text-[10px] text-gray-500 uppercase tracking-wider mb-1">Resolution Steps</div>
                      <div className="bg-gray-800/50 rounded-xl p-3 space-y-1">{err.resolution.map((r, j) => <div key={j} className="text-gray-300 text-xs">{r}</div>)}</div>
                    </div>
                    <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                      <div>
                        <div className="text-[10px] text-gray-500 uppercase tracking-wider mb-1">Preventive Measures</div>
                        <p className="text-green-400 text-xs flex items-start gap-1.5"><CheckCircle size={12} className="mt-0.5 shrink-0" />{err.prevention}</p>
                      </div>
                      <div>
                        <div className="text-[10px] text-gray-500 uppercase tracking-wider mb-1">Related Logs</div>
                        <p className="text-gray-500 text-xs font-mono">{err.relatedLogs}</p>
                      </div>
                    </div>
                  </div>
                </motion.div>
              )}
            </motion.div>
          )
        })}
      </div>
    </div>
  )
}
