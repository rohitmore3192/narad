export function OrgList() {
  return (
    <div>
      <div className="flex items-center justify-between mb-6">
        <h1 className="text-2xl font-semibold">Organizations</h1>
        <button className="px-4 py-2 bg-blue-600 text-white rounded-lg text-sm hover:bg-blue-700 transition-colors">
          + New Organization
        </button>
      </div>

      <div className="text-center py-16 text-gray-500 text-sm bg-white dark:bg-gray-900 rounded-lg border border-gray-200 dark:border-gray-800">
        No organizations
      </div>
    </div>
  )
}
