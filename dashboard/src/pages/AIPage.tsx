import { useState } from 'react'

export function AIPage() {
  const [mode, setMode] = useState('approval_required')

  const agents: any[] = []

  return (
    <div>
      <div className="flex items-center justify-between mb-6">
        <div>
          <h1 className="text-2xl font-semibold">AI Operations Command Center</h1>
          <p className="text-sm text-gray-500 mt-1">AI agents monitoring and managing your infrastructure</p>
        </div>
        <div className="flex gap-2">
          <select
            value={mode}
            onChange={e => setMode(e.target.value)}
            className="px-3 py-2 text-sm border rounded-lg bg-white dark:bg-gray-800 dark:border-gray-700"
          >
            <option value="advisory">Advisory Only</option>
            <option value="approval_required">Approval Required</option>
            <option value="autonomous">Fully Autonomous</option>
          </select>
          <button className="px-4 py-2 bg-purple-600 text-white rounded-lg text-sm hover:bg-purple-700">
            Generate Report
          </button>
        </div>
      </div>

      <div className="grid grid-cols-1 md:grid-cols-4 gap-4 mb-6">
        <ScoreCard label="Global Health" value={0} color="green" />
        <ScoreCard label="AI Health" value={0} color="green" />
        <ScoreCard label="Security Score" value={0} color="green" />
        <ScoreCard label="Maturity Level" value={0} color="purple" suffix="/5" />
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6 mb-6">
        <div className="bg-white dark:bg-gray-900 rounded-lg border border-gray-200 dark:border-gray-800 p-4">
          <h2 className="font-medium mb-3">Active AI Agents</h2>
          {agents.length === 0 ? (
            <div className="text-center py-8 text-gray-500 text-sm">No agents configured. AI operations require deployed agents.</div>
          ) : (
            <div className="space-y-2 max-h-80 overflow-y-auto">
              {agents.map((a: any) => (
                <div key={a.name} className="flex items-center justify-between p-2 rounded hover:bg-gray-50 dark:hover:bg-gray-800/50">
                  <div>
                    <div className="text-sm font-medium">{a.name}</div>
                    <div className="text-xs text-gray-500">{a.role}</div>
                  </div>
                  <span className="flex items-center gap-1 text-xs text-green-600">
                    <span className="w-2 h-2 rounded-full bg-green-500" />
                    {a.status}
                  </span>
                </div>
              ))}
            </div>
          )}
        </div>

        <div className="bg-white dark:bg-gray-900 rounded-lg border border-gray-200 dark:border-gray-800 p-4">
          <h2 className="font-medium mb-3">Executive Summary</h2>
          <div className="space-y-3 text-sm">
            <SummaryRow label="Infrastructure" value="0 servers" />
            <SummaryRow label="Incidents (24h)" value="0 open, 0 resolved" />
            <SummaryRow label="MTTR" value="0 minutes" />
            <SummaryRow label="Uptime" value="0%" />
            <SummaryRow label="AI Tasks (24h)" value="0 automated actions" />
            <SummaryRow label="Top Risk" value="No data available" />
          </div>
        </div>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        <div className="bg-white dark:bg-gray-900 rounded-lg border border-gray-200 dark:border-gray-800 p-4">
          <h2 className="font-medium mb-3">Digital Twin</h2>
          <div className="text-sm text-gray-500 mb-3">Real-time mirror of entire infrastructure</div>
          <div className="space-y-2">
            <button className="w-full text-left px-3 py-2 text-sm bg-gray-50 dark:bg-gray-800 rounded hover:bg-gray-100 dark:hover:bg-gray-700">
              Take Snapshot
            </button>
            <button className="w-full text-left px-3 py-2 text-sm bg-gray-50 dark:bg-gray-800 rounded hover:bg-gray-100 dark:hover:bg-gray-700">
              Simulate: Restart Server
            </button>
            <button className="w-full text-left px-3 py-2 text-sm bg-gray-50 dark:bg-gray-800 rounded hover:bg-gray-100 dark:hover:bg-gray-700">
              Simulate: Deploy Change
            </button>
            <button className="w-full text-left px-3 py-2 text-sm bg-gray-50 dark:bg-gray-800 rounded hover:bg-gray-100 dark:hover:bg-gray-700">
              Chaos Test: Kill Process
            </button>
          </div>
        </div>

        <div className="bg-white dark:bg-gray-900 rounded-lg border border-gray-200 dark:border-gray-800 p-4">
          <h2 className="font-medium mb-3">Pending Approvals</h2>
          <div className="text-sm text-green-500">No pending approvals — all clear</div>
        </div>

        <div className="bg-white dark:bg-gray-900 rounded-lg border border-gray-200 dark:border-gray-800 p-4">
          <h2 className="font-medium mb-3">LLM Providers</h2>
          <div className="space-y-2 text-sm">
            <ProviderRow name="DeepSeek V4 Pro" task="Infrastructure, RCA, Optimization" status="configured" />
            <ProviderRow name="OpenAI" task="Documentation, Knowledge" status="available" />
            <ProviderRow name="Claude" task="Architecture, Design Review" status="available" />
            <ProviderRow name="Local AI" task="Offline, Sensitive Data" status="active" />
          </div>
        </div>
      </div>
    </div>
  )
}

function ScoreCard({ label, value, color, suffix = '' }: { label: string; value: number; color: string; suffix?: string }) {
  const colors: Record<string, string> = { green: 'text-green-500', red: 'text-red-500', purple: 'text-purple-500' }
  return (
    <div className="bg-white dark:bg-gray-900 rounded-lg border border-gray-200 dark:border-gray-800 p-4">
      <div className="text-sm text-gray-500">{label}</div>
      <div className={`text-2xl font-bold ${colors[color]}`}>{value}{suffix}</div>
    </div>
  )
}

function SummaryRow({ label, value, severity }: { label: string; value: string; severity?: string }) {
  const sev: Record<string, string> = { medium: 'text-yellow-500', high: 'text-red-500' }
  return (
    <div className="flex justify-between">
      <span className="text-gray-500">{label}</span>
      <span className={severity ? sev[severity] : ''}>{value}</span>
    </div>
  )
}

function ProviderRow({ name, task, status }: { name: string; task: string; status: string }) {
  return (
    <div className="flex items-center justify-between p-2 bg-gray-50 dark:bg-gray-800 rounded">
      <div>
        <div className="text-sm font-medium">{name}</div>
        <div className="text-xs text-gray-500">{task}</div>
      </div>
      <span className={`text-xs px-2 py-0.5 rounded-full ${
        status === 'configured' ? 'bg-green-100 dark:bg-green-900 text-green-700 dark:text-green-300' :
        status === 'active' ? 'bg-blue-100 dark:bg-blue-900 text-blue-700 dark:text-blue-300' :
        'bg-gray-100 dark:bg-gray-700 text-gray-600 dark:text-gray-400'
      }`}>
        {status}
      </span>
    </div>
  )
}
