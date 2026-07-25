import { useNavigate } from 'react-router-dom'

const productColumns = [
  {
    title: 'Narad Platform',
    links: [
      { label: 'Dashboard', path: '/dashboard' },
      { label: 'Server Registry', path: '/servers' },
      { label: 'Connection Manager', path: '/connections' },
      { label: 'AI Command Center', path: '/ai' },
      { label: 'Setup Wizard', path: '/setup' },
      { label: 'Diagnostics', path: '/diagnostics' },
    ],
  },
  {
    title: 'AlgoIQ Products',
    links: [
      { label: 'ODIN Trading', path: '#' },
      { label: 'TalkDelta', path: '#' },
      { label: 'TalkOptions', path: '#' },
      { label: 'TalkOffice', path: '#' },
      { label: 'Delta XI', path: '#' },
      { label: 'Strategy Factory', path: '#' },
      { label: 'Kuber Alpha', path: '#' },
      { label: 'SimuTrade', path: '#' },
      { label: 'AALAP', path: '#' },
      { label: 'DXCC', path: '#' },
    ],
  },
  {
    title: 'Documentation',
    links: [
      { label: 'Knowledge Base', path: '/knowledge-base' },
      { label: 'API Reference', path: '/docs' },
      { label: 'FAQ', path: '/faq' },
      { label: 'Troubleshooting', path: '/troubleshooting' },
      { label: 'Terminology', path: '/terminology' },
      { label: 'Release Notes', path: '/docs' },
    ],
  },
  {
    title: 'Company',
    links: [
      { label: 'About AlgoIQ', path: '#' },
      { label: 'Contact', path: '#' },
      { label: 'Support', path: '/troubleshooting' },
      { label: 'Privacy Policy', path: '#' },
      { label: 'Terms of Service', path: '#' },
      { label: 'Security', path: '/troubleshooting' },
    ],
  },
]

export function Footer() {
  const navigate = useNavigate()

  return (
    <footer className="bg-gray-900 text-gray-300">
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-16">
        <div className="grid grid-cols-2 md:grid-cols-4 gap-8 mb-12">
          {productColumns.map(col => (
            <div key={col.title}>
              <h4 className="text-white font-semibold text-sm mb-4">{col.title}</h4>
              <ul className="space-y-2.5">
                {col.links.map(link => (
                  <li key={link.label}>
                    {link.path.startsWith('/') ? (
                      <button onClick={() => navigate(link.path)} className="text-gray-400 hover:text-white text-sm transition-colors">
                        {link.label}
                      </button>
                    ) : (
                      <span className="text-gray-500 text-sm">{link.label}</span>
                    )}
                  </li>
                ))}
              </ul>
            </div>
          ))}
        </div>

        <div className="border-t border-gray-800 pt-8 flex flex-col sm:flex-row items-center justify-between gap-4">
          <div className="flex items-center gap-3">
            <div className="w-8 h-8 rounded-lg bg-gradient-to-br from-blue-600 to-purple-600 flex items-center justify-center">
              <span className="text-white font-bold text-xs">N</span>
            </div>
            <span className="text-white font-semibold text-sm">Narad Engine</span>
            <span className="text-gray-500 text-sm">by AlgoIQ Software Solutions</span>
          </div>
          <div className="flex items-center gap-6 text-xs text-gray-500">
            <span>v1.0.0</span>
            <span>© 2026 AlgoIQ Software Solutions Pvt. Ltd.</span>
          </div>
        </div>
      </div>
    </footer>
  )
}
