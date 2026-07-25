export function UserList() {
  return (
    <div>
      <div className="flex items-center justify-between mb-6">
        <h1 className="text-2xl font-semibold">Users</h1>
        <button className="px-4 py-2 bg-blue-600 text-white rounded-lg text-sm hover:bg-blue-700 transition-colors">
          + Invite User
        </button>
      </div>

      <div className="bg-white dark:bg-gray-900 rounded-lg border border-gray-200 dark:border-gray-800 overflow-hidden">
        <table className="w-full">
          <thead>
            <tr className="border-b border-gray-200 dark:border-gray-800 text-left">
              <th className="p-3 text-sm font-medium text-gray-500 dark:text-gray-400">User</th>
              <th className="p-3 text-sm font-medium text-gray-500 dark:text-gray-400">Role</th>
              <th className="p-3 text-sm font-medium text-gray-500 dark:text-gray-400">Status</th>
              <th className="p-3 text-sm font-medium text-gray-500 dark:text-gray-400">Last Login</th>
            </tr>
          </thead>
          <tbody>
            <tr className="border-b border-gray-100 dark:border-gray-800 hover:bg-gray-50 dark:hover:bg-gray-800/50">
              <td className="p-3">
                <div className="flex items-center gap-3">
                  <div className="w-8 h-8 rounded-full bg-purple-600 flex items-center justify-center text-white text-xs font-medium">DK</div>
                  <div>
                    <div className="font-medium text-sm">Darshan Parekh</div>
                    <div className="text-xs text-gray-500">darshan@algoiq.com</div>
                  </div>
                </div>
              </td>
              <td className="p-3">
                <span className="px-2 py-1 text-xs rounded-full bg-blue-100 dark:bg-blue-900 text-blue-700 dark:text-blue-300">Super Admin</span>
              </td>
              <td className="p-3">
                <span className="flex items-center gap-1 text-sm text-green-600">
                  <span className="w-2 h-2 rounded-full bg-green-500" /> Active
                </span>
              </td>
              <td className="p-3 text-sm text-gray-500">2 hours ago</td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  )
}
