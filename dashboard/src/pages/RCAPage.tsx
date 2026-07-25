export function RCAPage() {
  return (
    <div>
      <h1 className="text-2xl font-semibold mb-6">RCA & Incidents</h1>
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <div className="bg-white dark:bg-gray-900 rounded-lg border border-gray-200 dark:border-gray-800 p-4">
          <h2 className="font-medium mb-3">Open Incidents</h2>
          <div className="text-center py-8 text-gray-500 text-sm">No open incidents.</div>
        </div>
        <div className="bg-white dark:bg-gray-900 rounded-lg border border-gray-200 dark:border-gray-800 p-4">
          <h2 className="font-medium mb-3">Recent RCA Reports</h2>
          <div className="text-center py-8 text-gray-500 text-sm">No RCA reports available.</div>
        </div>
      </div>
    </div>
  )
}
