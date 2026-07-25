import { useState } from 'react'
import {   Download, Copy, Check, Monitor, Terminal, Wrench } from 'lucide-react'

export function AgentInstallPage() {
  const [copied, setCopied] = useState<string | null>(null)
  const host = window.location.hostname + (window.location.port ? ':' + window.location.port : '')

  const linuxCmd = `curl -sSL http://${host}/api/v1/agent/install.sh | bash`
  const windowsCmd = `irm http://${host}/api/v1/agent/install.ps1 | iex`
  const manualLinux = `curl -sSL http://${host}/api/v1/agent/download/linux/amd64 -o /usr/local/bin/narad-agent
chmod +x /usr/local/bin/narad-agent
narad-agent --setup --ncc-url ${host}`

  const manualWin = `Invoke-WebRequest http://${host}/api/v1/agent/download/windows/amd64 -OutFile "C:\\Program Files\\Narad\\narad-agent.exe"
& "C:\\Program Files\\Narad\\narad-agent.exe" --setup --ncc-url ${host}`

  const copy = (cmd: string, label: string) => {
    navigator.clipboard.writeText(cmd)
    setCopied(label)
    setTimeout(() => setCopied(null), 2000)
  }

  return (
    <div className="p-6 space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold text-white flex items-center gap-3">
            <Download size={28} className="text-green-400" />
            Install Narad Agent
          </h1>
          <p className="text-gray-400 mt-1">Deploy the agent on your servers to connect them to Narad</p>
        </div>
      </div>

      <div className="grid lg:grid-cols-2 gap-6">
        <div className="glass rounded-xl border border-white/5 p-6 space-y-4">
          <div className="flex items-center gap-2">
            <Monitor size={18} className="text-orange-400" />
            <h2 className="text-white font-medium">Linux</h2>
          </div>
          <p className="text-gray-400 text-sm">One command on any Linux server (Ubuntu, Debian, RHEL)</p>
          <div className="bg-gray-950 rounded-lg p-4 font-mono text-sm text-green-400 relative group">
            {linuxCmd}
            <button onClick={() => copy(linuxCmd, 'linux')}
              className="absolute top-2 right-2 p-1.5 rounded bg-gray-800 hover:bg-gray-700 text-gray-400 hover:text-white transition-colors">
              {copied === 'linux' ? <Check size={14} className="text-green-400" /> : <Copy size={14} />}
            </button>
          </div>
        </div>

        <div className="glass rounded-xl border border-white/5 p-6 space-y-4">
          <div className="flex items-center gap-2">
            <Monitor size={18} className="text-blue-400" />
            <h2 className="text-white font-medium">Windows</h2>
          </div>
          <p className="text-gray-400 text-sm">PowerShell (Run as Administrator)</p>
          <div className="bg-gray-950 rounded-lg p-4 font-mono text-sm text-blue-400 relative group">
            {windowsCmd}
            <button onClick={() => copy(windowsCmd, 'windows')}
              className="absolute top-2 right-2 p-1.5 rounded bg-gray-800 hover:bg-gray-700 text-gray-400 hover:text-white transition-colors">
              {copied === 'windows' ? <Check size={14} className="text-green-400" /> : <Copy size={14} />}
            </button>
          </div>
        </div>
      </div>

      <div className="grid lg:grid-cols-2 gap-6">
        <div className="glass rounded-xl border border-white/5 p-6">
          <h3 className="text-sm font-medium text-gray-400 uppercase tracking-wider mb-3 flex items-center gap-2">
            <Terminal size={14} /> Manual Install — Linux
          </h3>
          <div className="bg-gray-950 rounded-lg p-4 font-mono text-xs text-gray-300 space-y-1">
            {manualLinux.split('\n').map((line, i) => (
              <div key={i}>{line}</div>
            ))}
          </div>
          <button onClick={() => copy(manualLinux, 'manual-linux')}
            className="mt-3 text-xs text-gray-400 hover:text-white flex items-center gap-1">
            {copied === 'manual-linux' ? <Check size={12} className="text-green-400" /> : <Copy size={12} />}
            Copy commands
          </button>
        </div>

        <div className="glass rounded-xl border border-white/5 p-6">
          <h3 className="text-sm font-medium text-gray-400 uppercase tracking-wider mb-3 flex items-center gap-2">
            <Terminal size={14} /> Manual Install — Windows
          </h3>
          <div className="bg-gray-950 rounded-lg p-4 font-mono text-xs text-gray-300 space-y-1">
            {manualWin.split('\n').map((line, i) => (
              <div key={i}>{line}</div>
            ))}
          </div>
          <button onClick={() => copy(manualWin, 'manual-win')}
            className="mt-3 text-xs text-gray-400 hover:text-white flex items-center gap-1">
            {copied === 'manual-win' ? <Check size={12} className="text-green-400" /> : <Copy size={12} />}
            Copy commands
          </button>
        </div>
      </div>

      <div className="glass rounded-xl border border-white/5 p-6">
        <h3 className="text-sm font-medium text-gray-400 uppercase tracking-wider mb-4 flex items-center gap-2">
          <Wrench size={14} /> What happens after installation
        </h3>
        <div className="grid sm:grid-cols-3 gap-4 text-sm">
          {[
            { step: '1', title: 'Auto-Detect', desc: 'Agent scans your server — OS, CPU, RAM, PM2 processes, IIS sites, Docker containers, installed runtimes' },
            { step: '2', title: 'Auto-Configure', desc: 'Generates agent.yaml with detected profile. Installs itself as a systemd service (Linux) or Windows Service.' },
            { step: '3', title: 'Auto-Register', desc: 'Connects to NCC via gRPC. Server appears in dashboard within seconds. Ready to manage.' },
          ].map(s => (
            <div key={s.step} className="space-y-2">
              <div className="w-8 h-8 rounded-lg bg-green-500/10 flex items-center justify-center text-green-400 font-bold text-sm">{s.step}</div>
              <div className="text-white font-medium">{s.title}</div>
              <div className="text-gray-500 text-xs">{s.desc}</div>
            </div>
          ))}
        </div>
      </div>
    </div>
  )
}
