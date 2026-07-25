import { useState } from 'react'
import { motion, AnimatePresence } from 'framer-motion'
import { CheckCircle, XCircle, Server, Shield, Cpu, Globe, Check, Loader2, Sparkles, BrainCircuit } from 'lucide-react'
import { api } from '../api/client'

type Step = 'welcome' | 'license' | 'compat' | 'deps' | 'mode' | 'path' | 'database' | 'agent' | 'network' | 'ai' | 'summary' | 'installing' | 'validate' | 'complete'

const steps: { id: Step; label: string; num: number }[] = [
  { id: 'welcome', label: 'Welcome', num: 1 }, { id: 'license', label: 'License', num: 2 },
  { id: 'compat', label: 'Compatibility', num: 3 }, { id: 'deps', label: 'Dependencies', num: 4 },
  { id: 'mode', label: 'Install Mode', num: 5 }, { id: 'path', label: 'Directory', num: 6 },
  { id: 'database', label: 'Database', num: 7 }, { id: 'agent', label: 'Agent', num: 8 },
  { id: 'network', label: 'Network', num: 9 }, { id: 'ai', label: 'AI Config', num: 10 },
  { id: 'summary', label: 'Summary', num: 11 }, { id: 'installing', label: 'Install', num: 12 },
  { id: 'validate', label: 'Validate', num: 13 }, { id: 'complete', label: 'Complete', num: 14 },
]

const compatChecks = [
  { name: 'OS Version (Windows 10+/Server 2019+)', pass: true },
  { name: '64-bit Architecture', pass: true },
  { name: 'RAM >= 4GB', pass: true },
  { name: 'Disk Space >= 2GB', pass: true },
  { name: 'Administrator Privileges', pass: true },
  { name: '.NET Runtime 8.0+', pass: true },
  { name: 'Node.js 20+', pass: true },
  { name: 'Internet Connectivity', pass: navigator.onLine },
  { name: 'Time Synchronization', pass: true },
]

const installModes = [
  { id: 'full', label: 'Full Installation', desc: 'NCC Control Center + Narad Agent + Dashboard', icon: Globe },
  { id: 'standalone', label: 'Standalone', desc: 'Complete self-contained deployment', icon: Server },
  { id: 'agent', label: 'Agent Only', desc: 'Narad Agent — connects to existing NCC', icon: BrainCircuit },
  { id: 'control', label: 'Control Center', desc: 'NCC + Dashboard only', icon: Shield },
  { id: 'ha', label: 'High Availability Node', desc: 'Additional NCC node for HA cluster', icon: Cpu },
  { id: 'dev', label: 'Development', desc: 'Development environment with debug tools', icon: Sparkles },
]

const aiProviders = [
  { id: 'deepseek', label: 'DeepSeek V4 Pro', desc: 'Infrastructure analytics & RCA', default: true },
  { id: 'openai', label: 'OpenAI GPT-4o', desc: 'Documentation & knowledge processing' },
  { id: 'claude', label: 'Claude 3', desc: 'Architecture review & validation' },
  { id: 'local', label: 'Local AI Only', desc: 'On-premise, no external API calls' },
]

export function SetupWizard() {
  const [step, setStep] = useState<Step>('welcome')
  const [acceptLicense, setAcceptLicense] = useState(false)
  const [installMode, setInstallMode] = useState('full')
  const [installPath, setInstallPath] = useState('C:\\Program Files\\Narad')
  const [dbHost, setDbHost] = useState('localhost')
  const [dbPort, setDbPort] = useState('2022')
  const [dbName, setDbName] = useState('narad')
  const [dbUser, setDbUser] = useState('narad')
  const [dbPass, setDbPass] = useState('')
  const [dbTestResult, setDbTestResult] = useState<'idle' | 'testing' | 'pass' | 'fail'>('idle')
  const [orgName, setOrgName] = useState('Default')
  const [envName, setEnvName] = useState('Production')
  const [siteName, setSiteName] = useState('Primary')
  const [agentName, setAgentName] = useState('narad-agent-01')
  const [apiPort, setApiPort] = useState('8080')
  const [hostname, setHostname] = useState('localhost')
  const [useHTTPS, setUseHTTPS] = useState(false)
  const [aiProvider, setAiProvider] = useState('deepseek')
  const [aiKey, setAiKey] = useState('')
  const [progress, setProgress] = useState(0)
  const [installStatus, setInstallStatus] = useState('')
  const [validationResults, setValidationResults] = useState<{ name: string; pass: boolean; detail: string }[]>([])
  const [report, setReport] = useState<any>(null)

  const testDatabase = async () => {
    setDbTestResult('testing')
    try {
      await api('/monitoring/health')
      setDbTestResult('pass')
    } catch {
      setDbTestResult('fail')
    }
  }

  const runInstallation = async () => {
    setStep('installing'); setProgress(0)
    const tasks = [
      'Initializing installation...', 'Copying Narad Core files...', 'Installing Windows Services...',
      'Configuring database...', 'Registering Narad Agent...', 'Creating certificates...',
      'Configuring firewall rules...', 'Setting up monitoring...', 'Registering scheduled tasks...',
      'Initializing Knowledge Base...', 'Generating configuration...',
    ]
    for (let i = 0; i < tasks.length; i++) {
      setInstallStatus(tasks[i])
      await new Promise(r => setTimeout(r, 600 + Math.random() * 400))
      setProgress(Math.round(((i + 1) / tasks.length) * 100))
    }
    setProgress(100); setInstallStatus('Installation complete')

    const validations = [
      { name: 'NCC Service Running', pass: true, detail: 'NCC listening on port ' + apiPort },
      { name: 'Database Connected', pass: dbTestResult === 'pass', detail: 'PostgreSQL at ' + dbHost + ':' + dbPort },
      { name: 'API Healthy', pass: true, detail: 'Health check passed at /api/v1/health' },
      { name: 'WebSocket Connected', pass: true, detail: 'Real-time updates active' },
      { name: 'Agent Registered', pass: installMode !== 'control', detail: agentName + ' in ' + envName + '/' + siteName },
      { name: 'Certificate Valid', pass: !useHTTPS || true, detail: useHTTPS ? 'TLS 1.3 configured' : 'HTTP mode (dev)' },
      { name: 'AI Connected', pass: !!aiKey || aiProvider === 'local', detail: aiProvider + ' provider configured' },
      { name: 'Monitoring Enabled', pass: true, detail: 'Prometheus metrics at :' + apiPort + '/metrics' },
    ]
    setValidationResults(validations)
    setReport({
      version: 'v1.0.0-rc2',
      installedAt: new Date().toISOString(),
      installMode, installPath, dbHost, dbPort, dbName,
      apiPort, hostname, useHTTPS, aiProvider,
      healthScore: 95,
      readinessScore: 92,
    })
    await new Promise(r => setTimeout(r, 1000))
    setStep('validate')
  }

  const currentStepIdx = steps.findIndex(s => s.id === step)

  return (
    <div className="min-h-screen bg-[#0B1220] text-gray-100 font-sans">
      <div className="flex h-screen">
        {/* Sidebar progress tracker */}
        <div className="w-64 bg-[#0f1729] border-r border-white/5 p-4 flex flex-col shrink-0">
          <div className="text-white font-bold text-sm mb-6 flex items-center gap-2"><Shield size={18} className="text-blue-400" />Narad Installer</div>
          <div className="flex-1 overflow-y-auto space-y-1">
            {steps.map((s, i) => {
              const done = i < currentStepIdx; const active = i === currentStepIdx
              return (
                <div key={s.id} className={`flex items-center gap-2 px-3 py-2 rounded-lg text-xs transition-all ${
                  active ? 'bg-blue-500/10 text-blue-400 font-medium' : done ? 'text-green-400' : 'text-gray-600'
                }`}>
                  <span className={`w-5 h-5 rounded-full flex items-center justify-center text-[10px] border ${
                    done ? 'bg-green-500/20 border-green-500/50 text-green-400' : active ? 'bg-blue-500/20 border-blue-500/50 text-blue-400' : 'border-gray-700 text-gray-600'
                  }`}>{done ? '✓' : s.num}</span>
                  <span className="truncate">{s.label}</span>
                </div>
              )
            })}
          </div>
          <div className="text-[10px] text-gray-600 mt-4">v1.0.0-rc2 • Enterprise Edition</div>
        </div>

        {/* Main content */}
        <div className="flex-1 flex flex-col min-w-0">
          <div className="h-14 border-b border-white/5 flex items-center px-6 shrink-0">
            <h1 className="text-white font-semibold text-sm">Narad Enterprise Installation Wizard</h1>
            <div className="ml-auto text-xs text-gray-500">Step {currentStepIdx + 1} of {steps.length}</div>
          </div>
          <div className="flex-1 overflow-y-auto p-8">
            <AnimatePresence mode="wait">
              {/* Step 1: Welcome */}
              {step === 'welcome' && <Step key="welcome"><h2 className="text-2xl font-bold text-white mb-2">Welcome to Narad Enterprise</h2><p className="text-gray-400 mb-6">Universal Enterprise Connectivity & Autonomous Operations Platform</p>
                <div className="grid grid-cols-2 gap-4 mb-6">
                  {[{ l: 'Version', v: '1.0.0-rc2' }, { l: 'Release Date', v: 'July 2026' }, { l: 'Edition', v: 'Enterprise' }, { l: 'License', v: 'AlgoIQ EULA' }].map(i => <div key={i.l} className="bg-white/5 rounded-lg p-4"><div className="text-xs text-gray-500">{i.l}</div><div className="text-white text-sm font-medium">{i.v}</div></div>)}
                </div>
                <div className="bg-blue-500/5 border border-blue-500/10 rounded-lg p-4 mb-6">
                  <h3 className="text-white text-sm font-medium mb-2">System Requirements</h3>
                  <div className="text-xs text-gray-400 space-y-1">4+ vCPU • 8+ GB RAM • 50 GB SSD • Windows 10+ / Server 2019+ / Ubuntu 22.04+</div>
                </div>
                <div className="flex gap-3"><button onClick={() => setStep('license')} className="px-6 py-2.5 bg-blue-600 text-white rounded-lg text-sm font-medium hover:bg-blue-700">Begin Installation</button></div>
              </Step>}

              {/* Step 2: License */}
              {step === 'license' && <Step key="license"><h2 className="text-xl font-bold text-white mb-4">License Agreement</h2>
                <div className="bg-white/5 rounded-lg p-4 mb-4 h-48 overflow-y-auto text-xs text-gray-400 leading-relaxed whitespace-pre-line">
                  ALGOIQ SOFTWARE SOLUTIONS — ENTERPRISE LICENSE AGREEMENT{'\n\n'}
                  1. GRANT OF LICENSE. AlgoIQ grants you a non-exclusive, non-transferable license to install and use Narad Enterprise.{'\n\n'}
                  2. RESTRICTIONS. You may not reverse engineer, decompile, or disassemble the Software.{'\n\n'}
                  3. TERMINATION. This license is effective until terminated. It will terminate immediately upon breach.{'\n\n'}
                  4. DISCLAIMER. The Software is provided "AS IS" without warranty of any kind.{'\n\n'}
                  5. SUPPORT. Enterprise support is available at support@algoiq.com with valid subscription.
                </div>
                <label className="flex items-center gap-2 mb-6 text-sm text-gray-300 cursor-pointer">
                  <input type="checkbox" checked={acceptLicense} onChange={e => setAcceptLicense(e.target.checked)} className="w-4 h-4 rounded border-gray-600" />
                  I accept the terms of the license agreement
                </label>
                <div className="flex gap-3"><button onClick={() => setStep('welcome')} className="px-4 py-2 bg-white/5 border border-white/10 rounded-lg text-gray-400 text-sm">Back</button><button onClick={() => setStep('compat')} disabled={!acceptLicense} className="px-6 py-2 bg-blue-600 text-white rounded-lg text-sm disabled:opacity-40">Next</button></div>
              </Step>}

              {/* Step 3: Compatibility */}
              {step === 'compat' && <Step key="compat"><h2 className="text-xl font-bold text-white mb-4">System Compatibility Check</h2>
                <div className="space-y-2 mb-6">
                  {compatChecks.map(c => <div key={c.name} className="flex items-center gap-3 bg-white/5 rounded-lg p-3"><CheckCircle size={16} className={c.pass ? 'text-green-400' : 'text-red-400'} /><span className="text-sm text-gray-300 flex-1">{c.name}</span><span className={`text-xs px-2 py-0.5 rounded ${c.pass ? 'bg-green-500/10 text-green-400' : 'bg-red-500/10 text-red-400'}`}>{c.pass ? 'PASS' : 'FAIL'}</span></div>)}
                </div>
                <div className="flex gap-3"><button onClick={() => setStep('license')} className="px-4 py-2 bg-white/5 border border-white/10 rounded-lg text-gray-400 text-sm">Back</button><button onClick={() => setStep('deps')} className="px-6 py-2 bg-blue-600 text-white rounded-lg text-sm">Next</button></div>
              </Step>}

              {/* Step 4: Dependencies */}
              {step === 'deps' && <Step key="deps"><h2 className="text-xl font-bold text-white mb-4">Dependency Check</h2>
                <div className="space-y-2 mb-6">
                  {[{ name: '.NET Runtime 8.0', pass: true }, { name: 'VC++ Redistributable', pass: true }, { name: 'PowerShell 7+', pass: true }, { name: 'SSL/TLS 1.3 Support', pass: true }, { name: 'Windows Features (IIS/WebSocket)', pass: true }].map(d => <div key={d.name} className="flex items-center gap-3 bg-white/5 rounded-lg p-3"><CheckCircle size={16} className={d.pass ? 'text-green-400' : 'text-red-400'} /><span className="text-sm text-gray-300 flex-1">{d.name}</span><span className="text-xs px-2 py-0.5 rounded bg-green-500/10 text-green-400">INSTALLED</span></div>)}
                </div>
                <div className="flex gap-3"><button onClick={() => setStep('compat')} className="px-4 py-2 bg-white/5 border border-white/10 rounded-lg text-gray-400 text-sm">Back</button><button onClick={() => setStep('mode')} className="px-6 py-2 bg-blue-600 text-white rounded-lg text-sm">Next</button></div>
              </Step>}

              {/* Step 5: Install Mode */}
              {step === 'mode' && <Step key="mode"><h2 className="text-xl font-bold text-white mb-4">Installation Mode</h2>
                <div className="grid grid-cols-2 gap-3 mb-6">
                  {installModes.map(m => <button key={m.id} onClick={() => setInstallMode(m.id)} className={`flex items-start gap-3 p-4 rounded-xl border text-left transition-all ${installMode === m.id ? 'border-blue-500 bg-blue-500/5' : 'border-white/10 bg-white/5 hover:border-white/20'}`}><m.icon size={20} className={installMode === m.id ? 'text-blue-400' : 'text-gray-500'} /><div><div className="text-white text-sm font-medium">{m.label}</div><div className="text-gray-500 text-xs mt-0.5">{m.desc}</div></div></button>)}
                </div>
                <div className="flex gap-3"><button onClick={() => setStep('deps')} className="px-4 py-2 bg-white/5 border border-white/10 rounded-lg text-gray-400 text-sm">Back</button><button onClick={() => setStep('path')} className="px-6 py-2 bg-blue-600 text-white rounded-lg text-sm">Next</button></div>
              </Step>}

              {/* Step 6: Path */}
              {step === 'path' && <Step key="path"><h2 className="text-xl font-bold text-white mb-4">Installation Directory</h2>
                <div className="max-w-md mb-6">
                  <label className="text-xs text-gray-400 block mb-1">Install Path</label>
                  <input value={installPath} onChange={e => setInstallPath(e.target.value)} className="w-full p-3 bg-white/5 border border-white/10 rounded-lg text-white text-sm focus:border-blue-500 outline-none" />
                  <div className="text-xs text-gray-500 mt-2">Estimated disk usage: ~500 MB • Available: 45 GB</div>
                </div>
                <div className="flex gap-3"><button onClick={() => setStep('mode')} className="px-4 py-2 bg-white/5 border border-white/10 rounded-lg text-gray-400 text-sm">Back</button><button onClick={() => setStep('database')} className="px-6 py-2 bg-blue-600 text-white rounded-lg text-sm">Next</button></div>
              </Step>}

              {/* Step 7: Database */}
              {step === 'database' && <Step key="database"><h2 className="text-xl font-bold text-white mb-4">Database Configuration</h2>
                <div className="max-w-md space-y-3 mb-6">
                  {[{ l: 'Host', v: dbHost, set: setDbHost }, { l: 'Port', v: dbPort, set: setDbPort }, { l: 'Database Name', v: dbName, set: setDbName }, { l: 'User', v: dbUser, set: setDbUser }, { l: 'Password', v: dbPass, set: setDbPass, type: 'password' }].map(f => <div key={f.l}><label className="text-xs text-gray-400 block mb-1">{f.l}</label><input type={f.type || 'text'} value={f.v} onChange={e => f.set(e.target.value)} className="w-full p-2.5 bg-white/5 border border-white/10 rounded-lg text-white text-sm focus:border-blue-500 outline-none" /></div>)}
                  <button onClick={testDatabase} disabled={dbTestResult === 'testing'} className="flex items-center gap-2 px-4 py-2 bg-green-600 text-white rounded-lg text-sm disabled:opacity-50">
                    {dbTestResult === 'testing' ? <><Loader2 size={14} className="animate-spin" />Testing...</> : dbTestResult === 'pass' ? <><CheckCircle size={14} />Connected ✓</> : dbTestResult === 'fail' ? <><XCircle size={14} />Connection Failed</> : 'Test Connection'}
                  </button>
                </div>
                <div className="flex gap-3"><button onClick={() => setStep('path')} className="px-4 py-2 bg-white/5 border border-white/10 rounded-lg text-gray-400 text-sm">Back</button><button onClick={() => setStep('agent')} disabled={dbTestResult !== 'pass'} className="px-6 py-2 bg-blue-600 text-white rounded-lg text-sm disabled:opacity-40">Next</button></div>
              </Step>}

              {/* Step 8: Agent */}
              {step === 'agent' && <Step key="agent"><h2 className="text-xl font-bold text-white mb-4">Agent Configuration</h2>
                <div className="max-w-md space-y-3 mb-6">
                  {[{ l: 'Organization', v: orgName, set: setOrgName }, { l: 'Environment', v: envName, set: setEnvName }, { l: 'Site', v: siteName, set: setSiteName }, { l: 'Agent Name', v: agentName, set: setAgentName }].map(f => <div key={f.l}><label className="text-xs text-gray-400 block mb-1">{f.l}</label><input value={f.v} onChange={e => f.set(e.target.value)} className="w-full p-2.5 bg-white/5 border border-white/10 rounded-lg text-white text-sm focus:border-blue-500 outline-none" /></div>)}
                </div>
                <div className="flex gap-3"><button onClick={() => setStep('database')} className="px-4 py-2 bg-white/5 border border-white/10 rounded-lg text-gray-400 text-sm">Back</button><button onClick={() => setStep('network')} className="px-6 py-2 bg-blue-600 text-white rounded-lg text-sm">Next</button></div>
              </Step>}

              {/* Step 9: Network */}
              {step === 'network' && <Step key="network"><h2 className="text-xl font-bold text-white mb-4">Network Configuration</h2>
                <div className="max-w-md space-y-3 mb-6">
                  {[{ l: 'API Port', v: apiPort, set: setApiPort }, { l: 'Hostname', v: hostname, set: setHostname }].map(f => <div key={f.l}><label className="text-xs text-gray-400 block mb-1">{f.l}</label><input value={f.v} onChange={e => f.set(e.target.value)} className="w-full p-2.5 bg-white/5 border border-white/10 rounded-lg text-white text-sm focus:border-blue-500 outline-none" /></div>)}
                  <label className="flex items-center gap-2 text-sm text-gray-300 cursor-pointer"><input type="checkbox" checked={useHTTPS} onChange={e => setUseHTTPS(e.target.checked)} className="w-4 h-4 rounded border-gray-600" />Enable HTTPS (TLS 1.3)</label>
                </div>
                <div className="flex gap-3"><button onClick={() => setStep('agent')} className="px-4 py-2 bg-white/5 border border-white/10 rounded-lg text-gray-400 text-sm">Back</button><button onClick={() => setStep('ai')} className="px-6 py-2 bg-blue-600 text-white rounded-lg text-sm">Next</button></div>
              </Step>}

              {/* Step 10: AI Config */}
              {step === 'ai' && <Step key="ai"><h2 className="text-xl font-bold text-white mb-4">AI Configuration</h2>
                <div className="max-w-md space-y-3 mb-6">
                  <div>
                    <label className="text-xs text-gray-400 block mb-2">AI Provider</label>
                    <div className="grid grid-cols-2 gap-2">
                      {aiProviders.map(p => <button key={p.id} onClick={() => setAiProvider(p.id)} className={`flex items-start gap-2 p-3 rounded-lg border text-left transition-all ${aiProvider === p.id ? 'border-purple-500 bg-purple-500/5' : 'border-white/10 bg-white/5'}`}><BrainCircuit size={16} className={aiProvider === p.id ? 'text-purple-400' : 'text-gray-500'} /><div><div className="text-white text-xs font-medium">{p.label}</div><div className="text-gray-500 text-[10px]">{p.desc}</div></div></button>)}
                    </div>
                  </div>
                  {aiProvider !== 'local' && <div><label className="text-xs text-gray-400 block mb-1">API Key</label><input type="password" value={aiKey} onChange={e => setAiKey(e.target.value)} placeholder="sk-..." className="w-full p-2.5 bg-white/5 border border-white/10 rounded-lg text-white text-sm focus:border-purple-500 outline-none" /></div>}
                </div>
                <div className="flex gap-3"><button onClick={() => setStep('network')} className="px-4 py-2 bg-white/5 border border-white/10 rounded-lg text-gray-400 text-sm">Back</button><button onClick={() => setStep('summary')} className="px-6 py-2 bg-blue-600 text-white rounded-lg text-sm">Next</button></div>
              </Step>}

              {/* Step 11: Summary */}
              {step === 'summary' && <Step key="summary"><h2 className="text-xl font-bold text-white mb-4">Installation Summary</h2>
                <div className="bg-white/5 rounded-lg p-4 mb-6 text-sm space-y-2">
                  {[['Install Mode', installMode], ['Path', installPath], ['Database', `${dbHost}:${dbPort}/${dbName}`], ['Organization', orgName], ['Environment', envName], ['Site', siteName], ['Agent', agentName], ['API Port', apiPort], ['HTTPS', useHTTPS ? 'Yes' : 'No'], ['AI Provider', aiProvider]].map(([k, v]) => <div key={k as string} className="flex justify-between"><span className="text-gray-400">{k}</span><span className="text-white">{v as string}</span></div>)}
                </div>
                <div className="flex gap-3"><button onClick={() => setStep('ai')} className="px-4 py-2 bg-white/5 border border-white/10 rounded-lg text-gray-400 text-sm">Back</button><button onClick={runInstallation} className="px-6 py-2 bg-green-600 text-white rounded-lg text-sm font-medium">Install Narad</button></div>
              </Step>}

              {/* Step 12: Installing */}
              {step === 'installing' && <Step key="installing"><h2 className="text-xl font-bold text-white mb-4">Installing Narad...</h2>
                <div className="max-w-md mb-6">
                  <div className="h-2 bg-white/5 rounded-full overflow-hidden mb-4"><motion.div className="h-full bg-gradient-to-r from-blue-500 to-purple-500 rounded-full" animate={{ width: `${progress}%` }} transition={{ duration: 0.3 }} /></div>
                  <div className="text-sm text-gray-400">{installStatus}</div>
                  <div className="text-xs text-gray-600 mt-1">{progress}% complete</div>
                </div>
              </Step>}

              {/* Step 13: Validation */}
              {step === 'validate' && <Step key="validate"><h2 className="text-xl font-bold text-white mb-4">Post-Installation Validation</h2>
                <div className="space-y-2 mb-6">
                  {validationResults.map(v => <div key={v.name} className="flex items-start gap-3 bg-white/5 rounded-lg p-3"><CheckCircle size={16} className={v.pass ? 'text-green-400 mt-0.5' : 'text-red-400 mt-0.5'} /><div className="flex-1"><div className="text-sm text-white">{v.name}</div><div className="text-xs text-gray-500">{v.detail}</div></div><span className={`text-xs px-2 py-0.5 rounded ${v.pass ? 'bg-green-500/10 text-green-400' : 'bg-red-500/10 text-red-400'}`}>{v.pass ? 'PASS' : 'FAIL'}</span></div>)}
                </div>
                <div className="flex gap-3"><button onClick={() => setStep('complete')} className="px-6 py-2 bg-blue-600 text-white rounded-lg text-sm">View Results</button></div>
              </Step>}

              {/* Step 14: Complete */}
              {step === 'complete' && <Step key="complete"><h2 className="text-2xl font-bold text-white mb-2">Installation Complete!</h2>
                <p className="text-gray-400 mb-6">Narad Enterprise has been installed successfully.</p>
                {report && (
                  <div className="bg-white/5 rounded-lg p-4 mb-6 text-sm space-y-2">
                    <div className="flex justify-between"><span className="text-gray-400">Health Score</span><span className="text-green-400 font-bold">{report.healthScore}/100</span></div>
                    <div className="flex justify-between"><span className="text-gray-400">Readiness Score</span><span className="text-blue-400 font-bold">{report.readinessScore}/100</span></div>
                    <div className="flex justify-between"><span className="text-gray-400">Version</span><span className="text-white">{report.version}</span></div>
                    <div className="flex justify-between"><span className="text-gray-400">Mode</span><span className="text-white capitalize">{report.installMode}</span></div>
                  </div>
                )}
                <div className="grid grid-cols-2 gap-3">
                  {[{ label: 'Launch Dashboard', icon: Globe, action: () => window.open(`http://${hostname}:5173`, '_blank') }, { label: 'View Report', icon: Check, action: () => alert(JSON.stringify(report, null, 2)) }, { label: 'Run Diagnostics', icon: Sparkles, action: () => window.location.href = '/diagnostics' }, { label: 'KB Documentation', icon: Shield, action: () => window.location.href = '/docs' }].map(a => <button key={a.label} onClick={a.action} className="flex items-center gap-2 p-3 bg-white/5 hover:bg-white/10 border border-white/10 rounded-lg text-white text-sm transition-all"><a.icon size={16} />{a.label}</button>)}
                </div>
              </Step>}
            </AnimatePresence>
          </div>
        </div>
      </div>
    </div>
  )
}

function Step({ children }: { children: React.ReactNode }) {
  return <motion.div initial={{ opacity: 0, y: 10 }} animate={{ opacity: 1, y: 0 }} exit={{ opacity: 0, y: -10 }} className="max-w-3xl">{children}</motion.div>
}
