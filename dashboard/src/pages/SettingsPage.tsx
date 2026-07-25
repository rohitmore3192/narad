export function SettingsPage() {
  return (
    <div>
      <h1 className="text-2xl font-semibold mb-6">Settings</h1>
      <div className="flex gap-6">
        <nav className="w-56 shrink-0 space-y-1">
          <SettingsNavItem label="General" active />
          <SettingsNavItem label="Security" />
          <SettingsNavItem label="Notifications" />
          <SettingsNavItem label="Monitoring" />
          <SettingsNavItem label="Integrations" />
          <SettingsNavItem label="Backup" />
          <SettingsNavItem label="Audit Log" />
        </nav>
        <div className="flex-1 bg-white dark:bg-gray-900 rounded-lg border border-gray-200 dark:border-gray-800 p-6">
          <h2 className="font-medium mb-4">General Settings</h2>
          <div className="space-y-4">
            <div>
              <label className="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">Instance Name</label>
              <input className="w-full px-3 py-2 border rounded-lg bg-white dark:bg-gray-800 dark:border-gray-700 text-sm" defaultValue="Narad" />
            </div>
            <div>
              <label className="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">Default Environment</label>
              <select className="w-full px-3 py-2 border rounded-lg bg-white dark:bg-gray-800 dark:border-gray-700 text-sm">
                <option>Development</option>
                <option>Staging</option>
                <option>UAT</option>
                <option>Production</option>
              </select>
            </div>
            <div>
              <label className="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">Timezone</label>
              <select className="w-full px-3 py-2 border rounded-lg bg-white dark:bg-gray-800 dark:border-gray-700 text-sm">
                <option>Asia/Kolkata (UTC+5:30)</option>
                <option>America/New_York (UTC-5)</option>
                <option>Europe/London (UTC+0)</option>
              </select>
            </div>
            <div className="flex items-center justify-between pt-4 border-t border-gray-200 dark:border-gray-800">
              <div>
                <div className="text-sm font-medium">Dark Mode</div>
                <div className="text-xs text-gray-500">Toggle dark/light theme</div>
              </div>
              <div className="w-11 h-6 bg-blue-600 rounded-full relative cursor-pointer">
                <div className="w-5 h-5 bg-white rounded-full absolute right-0.5 top-0.5" />
              </div>
            </div>
            <button className="px-4 py-2 bg-blue-600 text-white rounded-lg text-sm hover:bg-blue-700 mt-4">Save Changes</button>
          </div>
        </div>
      </div>
    </div>
  )
}

function SettingsNavItem({ label, active }: { label: string; active?: boolean }) {
  return (
    <button className={`w-full text-left px-3 py-2 rounded-lg text-sm transition-colors ${
      active ? 'bg-blue-50 dark:bg-blue-900/30 text-blue-700 dark:text-blue-400 font-medium' : 'text-gray-600 dark:text-gray-400 hover:bg-gray-100 dark:hover:bg-gray-800'
    }`}>
      {label}
    </button>
  )
}
