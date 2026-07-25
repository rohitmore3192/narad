export function DocsPage() {
  const docs: any[] = []

  return (
    <div>
      <div className="flex items-center justify-between mb-6">
        <h1 className="text-2xl font-semibold">Documentation</h1>
        <div className="relative">
          <input placeholder="Search documentation..." className="px-3 py-1.5 text-sm border rounded-lg bg-white dark:bg-gray-800 dark:border-gray-700 w-64" />
        </div>
      </div>
      {docs.length === 0 ? (
        <div className="text-center py-16 text-gray-500 text-sm bg-white dark:bg-gray-900 rounded-lg border border-gray-200 dark:border-gray-800">
          No documentation pages
        </div>
      ) : (
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
          {docs.map(doc => (
            <a key={doc.title} href={doc.href} className="block bg-white dark:bg-gray-900 rounded-lg border border-gray-200 dark:border-gray-800 p-4 hover:shadow-md transition-shadow">
              <div className="font-medium text-sm">{doc.title}</div>
              <div className="text-xs text-gray-500 mt-1">{doc.desc}</div>
            </a>
          ))}
        </div>
      )}
    </div>
  )
}
