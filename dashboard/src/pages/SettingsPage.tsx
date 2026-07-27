import { useState } from 'react'

const tabs = ['General', 'Security', 'Notifications', 'Monitoring', 'Integrations', 'Backup', 'Audit Log']

export function SettingsPage() {
  const [active, setActive] = useState('General')

  return (
    <div className="p-6">
      <h1 className="text-2xl font-bold text-white mb-6">Settings</h1>
      <div className="flex gap-6">
        <nav className="w-52 shrink-0 space-y-0.5">
          {tabs.map(tab => (
            <button key={tab} onClick={() => setActive(tab)}
              className={`w-full text-left px-3 py-2 rounded-lg text-sm transition-colors ${
                active === tab ? 'bg-blue-500/10 text-blue-400 font-medium' : 'text-gray-400 hover:text-white hover:bg-white/5'
              }`}>{tab}</button>
          ))}
        </nav>
        <div className="flex-1 glass rounded-xl border border-white/5 p-6">
          {active === 'General' && <GeneralTab />}
          {active === 'Security' && <PlaceholderTab title="Security" />}
          {active === 'Notifications' && <PlaceholderTab title="Notifications" />}
          {active === 'Monitoring' && <PlaceholderTab title="Monitoring" />}
          {active === 'Integrations' && <PlaceholderTab title="Integrations" />}
          {active === 'Backup' && <PlaceholderTab title="Backup" />}
          {active === 'Audit Log' && <PlaceholderTab title="Audit Log" />}
        </div>
      </div>
    </div>
  )
}

function GeneralTab() {
  return (
    <div>
      <h2 className="text-white font-medium mb-4">General Settings</h2>
      <div className="space-y-4">
        <div>
          <label className="block text-xs font-medium text-gray-400 mb-1 uppercase tracking-wider">Instance Name</label>
          <input className="w-full px-3 py-2.5 bg-gray-800 border border-gray-700 rounded-lg text-gray-200 text-sm focus:outline-none focus:border-blue-500" defaultValue="Narad" />
        </div>
        <div>
          <label className="block text-xs font-medium text-gray-400 mb-1 uppercase tracking-wider">Default Environment</label>
          <select className="w-full px-3 py-2.5 bg-gray-800 border border-gray-700 rounded-lg text-gray-200 text-sm focus:outline-none focus:border-blue-500">
            <option>Development</option><option>Staging</option><option>UAT</option><option>Production</option>
          </select>
        </div>
        <div>
          <label className="block text-xs font-medium text-gray-400 mb-1 uppercase tracking-wider">Timezone</label>
          <select className="w-full px-3 py-2.5 bg-gray-800 border border-gray-700 rounded-lg text-gray-200 text-sm focus:outline-none focus:border-blue-500">
            <option>Asia/Kolkata (UTC+5:30)</option><option>America/New_York (UTC-5)</option><option>Europe/London (UTC+0)</option>
          </select>
        </div>
        <div className="flex items-center justify-between pt-4 border-t border-white/5">
          <div><div className="text-sm text-gray-200 font-medium">Dark Mode</div><div className="text-xs text-gray-500">Toggle dark/light theme</div></div>
          <div className="w-11 h-6 bg-blue-600 rounded-full relative cursor-pointer"><div className="w-5 h-5 bg-white rounded-full absolute right-0.5 top-0.5" /></div>
        </div>
        <button className="px-4 py-2 bg-blue-600 hover:bg-blue-700 text-white rounded-lg text-sm transition-colors">Save Changes</button>
      </div>
    </div>
  )
}

function PlaceholderTab({ title }: { title: string }) {
  return (
    <div className="text-center py-16">
      <div className="text-gray-500 text-sm">{title} settings</div>
      <div className="text-gray-600 text-xs mt-1">Configure {title.toLowerCase()} options here</div>
    </div>
  )
}
