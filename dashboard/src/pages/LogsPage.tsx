export function LogsPage() {
  return (
    <div>
      <h1 className="text-2xl font-semibold mb-6">Log Viewer</h1>
      <div className="bg-white dark:bg-gray-900 rounded-lg border border-gray-200 dark:border-gray-800 mb-4 p-3 flex gap-3">
        <input placeholder="Search logs..." className="flex-1 px-3 py-1.5 text-sm border rounded-lg bg-white dark:bg-gray-800 dark:border-gray-700" />
        <select className="px-3 py-1.5 text-sm border rounded-lg bg-white dark:bg-gray-800 dark:border-gray-700">
          <option>All Levels</option>
          <option>ERROR</option>
          <option>WARN</option>
          <option>INFO</option>
          <option>DEBUG</option>
        </select>
        <select className="px-3 py-1.5 text-sm border rounded-lg bg-white dark:bg-gray-800 dark:border-gray-700">
          <option>Last 1 hour</option>
          <option>Last 6 hours</option>
          <option>Last 24 hours</option>
          <option>Last 7 days</option>
        </select>
        <button className="px-4 py-1.5 bg-blue-600 text-white rounded-lg text-sm hover:bg-blue-700">Search</button>
      </div>
      <div className="bg-gray-950 rounded-lg border border-gray-800 p-4 font-mono text-xs max-h-[600px] flex items-center justify-center">
        <span className="text-gray-500">No logs ingested. Deploy agents to start collecting logs.</span>
      </div>
    </div>
  )
}
