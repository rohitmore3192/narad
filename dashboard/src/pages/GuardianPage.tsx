import { useState } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import {   Shield, Scan, AlertTriangle, CheckCircle, XCircle, FileSearch, Lock, Archive } from 'lucide-react'

const BASE = 'http://localhost:8080/api/v2/guardian'

async function fetchJSON(path: string, opts?: RequestInit) {
  const token = localStorage.getItem('narad_token')
  const headers: Record<string, string> = { 'Content-Type': 'application/json' }
  if (token) headers['Authorization'] = `Bearer ${token}`
  const res = await fetch(`${BASE}${path}`, { headers, ...opts })
  return res.json()
}

export function GuardianPage() {
  const [projectPath, setProjectPath] = useState('')
  const [scannedId, setScannedId] = useState<string | null>(null)
  const queryClient = useQueryClient()

  const { data: scansData } = useQuery({ queryKey: ['guardian-scans'], queryFn: () => fetchJSON('/scans'), refetchInterval: 15000 })
  const { data: quarantineData } = useQuery({ queryKey: ['guardian-quarantine'], queryFn: () => fetchJSON('/quarantine'), refetchInterval: 15000 })
  const { data: scanDetail } = useQuery({ queryKey: ['guardian-scan', scannedId], queryFn: () => scannedId ? fetchJSON(`/scans/${scannedId}`) : null, enabled: !!scannedId })

  const scanMut = useMutation({
    mutationFn: (path: string) => fetchJSON('/scan', { method: 'POST', body: JSON.stringify({ project_path: path }) }),
    onSuccess: (data) => { setScannedId(data.report.id); queryClient.invalidateQueries({ queryKey: ['guardian-scans'] }) },
  })

  const restoreMut = useMutation({
    mutationFn: (id: string) => fetchJSON(`/quarantine/${id}/restore`, { method: 'POST', body: JSON.stringify({ approved_by: 'admin' }) }),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['guardian-quarantine'] }),
  })

  const scans = scansData?.data || []
  const quarantined = quarantineData?.data || []
  const report = scanDetail?.report
  const findings = scanDetail?.findings || []

  return (
    <div className="p-6 space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold text-white flex items-center gap-3">
            <Shield size={28} className="text-emerald-400" /> Narad Guardian
          </h1>
          <p className="text-gray-400 mt-1">Enterprise Code Integrity & Supply Chain Security</p>
        </div>
      </div>

      <div className="glass rounded-xl border border-white/5 p-6">
        <h3 className="text-sm font-medium text-gray-400 uppercase tracking-wider mb-3 flex items-center gap-2">
          <Scan size={14} /> Scan Project
        </h3>
        <div className="flex gap-3">
          <input type="text" value={projectPath} onChange={e => setProjectPath(e.target.value)}
            placeholder="Project path (e.g., /home/user/myapp)"
            className="flex-1 bg-gray-800 border border-gray-700 rounded-lg px-4 py-2.5 text-gray-200 text-sm focus:outline-none focus:border-emerald-500" />
          <button onClick={() => scanMut.mutate(projectPath)} disabled={scanMut.isPending || !projectPath}
            className="px-6 py-2.5 bg-emerald-600 hover:bg-emerald-700 disabled:opacity-50 text-white rounded-lg text-sm font-medium flex items-center gap-2 transition-colors">
            <Shield size={14} /> Scan Now
          </button>
        </div>
      </div>

      {report && (
        <div className="grid grid-cols-2 md:grid-cols-6 gap-3">
          {[
            { label: 'Files', value: report.total_files, icon: FileSearch, color: 'text-blue-400' },
            { label: 'Safe', value: report.safe_files, icon: CheckCircle, color: 'text-green-400' },
            { label: 'Findings', value: report.findings, icon: AlertTriangle, color: report.findings > 0 ? 'text-red-400' : 'text-green-400' },
            { label: 'Secrets', value: report.secrets_found, icon: Lock, color: report.secrets_found > 0 ? 'text-red-400' : 'text-green-400' },
            { label: 'Malware', value: report.malware_found, icon: XCircle, color: report.malware_found > 0 ? 'text-red-400' : 'text-green-400' },
            { label: 'Score', value: `${report.integrity_score}%`, icon: Shield, color: report.integrity_score > 90 ? 'text-green-400' : 'text-yellow-400' },
          ].map(s => (
            <div key={s.label} className="glass rounded-xl border border-white/5 p-4 text-center">
              <s.icon size={16} className={s.color + ' mx-auto mb-1'} />
              <div className="text-lg font-bold text-white">{s.value}</div>
              <div className="text-[10px] text-gray-500">{s.label}</div>
            </div>
          ))}
        </div>
      )}

      <div className="grid lg:grid-cols-2 gap-6">
        <div className="glass rounded-xl border border-white/5 p-4">
          <h3 className="text-sm font-medium text-gray-400 uppercase tracking-wider mb-3">Scan History</h3>
          <div className="space-y-2 max-h-80 overflow-y-auto">
            {scans.map((s: any) => (
              <button key={s.id} onClick={() => setScannedId(s.id)}
                className={`w-full text-left p-3 rounded-lg border text-xs transition-all ${
                  scannedId === s.id ? 'border-emerald-500/50 bg-emerald-500/5' : 'border-white/5 hover:border-white/10'
                }`}>
                <div className="flex items-center justify-between">
                  <span className="text-gray-200 font-medium truncate max-w-[200px]">{s.project_path}</span>
                  <span className={`px-2 py-0.5 rounded-full text-[10px] ${s.status==='clean'?'bg-green-500/20 text-green-400':s.status==='blocked'?'bg-red-500/20 text-red-400':'bg-yellow-500/20 text-yellow-400'}`}>{s.status}</span>
                </div>
                <div className="text-gray-600 mt-1">{s.total_files} files · {s.findings} findings · score {s.integrity_score}%</div>
              </button>
            ))}
          </div>
        </div>

        <div className="glass rounded-xl border border-white/5 p-4">
          <h3 className="text-sm font-medium text-gray-400 uppercase tracking-wider mb-3 flex items-center gap-2">
            <Archive size={14} /> Quarantined Files ({quarantined.length})
          </h3>
          <div className="space-y-2 max-h-80 overflow-y-auto">
            {quarantined.map((q: any) => (
              <div key={q.id} className="border border-red-500/10 rounded-lg p-3 bg-red-500/5">
                <div className="flex items-center justify-between mb-1">
                  <span className="text-xs text-gray-300 font-mono truncate max-w-[250px]">{q.original_path}</span>
                  <button onClick={() => restoreMut.mutate(q.id)}
                    className="text-[10px] px-2 py-0.5 rounded bg-green-600/20 text-green-400 hover:bg-green-600/30 transition-colors">Restore</button>
                </div>
                <div className="text-[10px] text-gray-500">{q.reason}</div>
              </div>
            ))}
            {quarantined.length === 0 && <p className="text-gray-600 text-xs text-center py-6">No quarantined files</p>}
          </div>
        </div>
      </div>

      {findings.length > 0 && (
        <div className="glass rounded-xl border border-white/5 p-4">
          <h3 className="text-sm font-medium text-gray-400 uppercase tracking-wider mb-3">Findings ({findings.length})</h3>
          <div className="space-y-1.5 max-h-96 overflow-y-auto">
            {findings.map((f: any, i: number) => (
              <div key={i} className={`flex items-start gap-3 p-2.5 rounded-lg text-xs ${
                f.severity === 'critical' ? 'bg-red-500/10 border border-red-500/20' :
                f.severity === 'high' ? 'bg-orange-500/10 border border-orange-500/20' :
                'bg-yellow-500/10 border border-yellow-500/20'
              }`}>
                <span className={`shrink-0 mt-0.5 ${f.severity==='critical'?'text-red-400':f.severity==='high'?'text-orange-400':'text-yellow-400'}`}>
                  {f.severity === 'critical' ? '🔴' : f.severity === 'high' ? '🟠' : '🟡'}
                </span>
                <div className="min-w-0">
                  <div className="text-gray-200 font-medium">{f.rule}</div>
                  <div className="text-gray-400 truncate">{f.file}:{f.line}</div>
                  <div className="text-gray-500">{f.message}</div>
                </div>
              </div>
            ))}
          </div>
        </div>
      )}
    </div>
  )
}
