import { useState } from 'react'
import { motion, AnimatePresence } from 'framer-motion'
import { Search, FileText, Sparkles } from 'lucide-react'

interface SearchResult {
  id: string
  title: string
  content: string
  source: string
  category: string
  relevance: number
  icon: any
}

const mockResults: SearchResult[] = []

const categories = ['All', 'API Documentation', 'Architecture', 'Design Spec', 'Security', 'Documentation', 'Help', 'Database']

export function AISearchPage() {
  const [query, setQuery] = useState('')
  const [results, setResults] = useState<SearchResult[]>([])
  const [searched, setSearched] = useState(false)
  const [activeCategory, setActiveCategory] = useState('All')

  const handleSearch = () => {
    if (!query.trim()) return
    const q = query.toLowerCase()
    const filtered = mockResults.filter(r => {
      const matches = r.title.toLowerCase().includes(q) || r.content.toLowerCase().includes(q)
      const catMatch = activeCategory === 'All' || r.category === activeCategory
      return matches && catMatch
    })
    setResults(filtered)
    setSearched(true)
  }

  const handleKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === 'Enter') handleSearch()
  }

  return (
    <div className="max-w-4xl mx-auto">
      <motion.div initial={{ opacity: 0, y: -10 }} animate={{ opacity: 1, y: 0 }} className="mb-6">
        <h1 className="text-2xl font-bold text-white flex items-center gap-2">
          <Search size={22} className="text-blue-400" />
          AI Search
        </h1>
        <p className="text-gray-400 text-sm mt-1">Semantic search across all documentation, architecture, and platform data</p>
      </motion.div>

      {/* Search Bar */}
      <motion.div
        initial={{ opacity: 0, scale: 0.98 }}
        animate={{ opacity: 1, scale: 1 }}
        transition={{ delay: 0.1 }}
        className="relative mb-4"
      >
        <div className="flex gap-2">
          <div className="relative flex-1">
            <Search size={16} className="absolute left-4 top-1/2 -translate-y-1/2 text-gray-500" />
            <input
              value={query}
              onChange={e => setQuery(e.target.value)}
              onKeyDown={handleKeyDown}
              placeholder='Search across documentation, APIs, architecture, guides... (e.g., "connection manager", "RBAC", "tunnel")'
              className="w-full pl-11 pr-4 py-3.5 bg-gray-900/80 border border-gray-800 rounded-2xl text-white text-sm
                placeholder-gray-500 focus:outline-none focus:border-blue-500 focus:ring-1 focus:ring-blue-500/30 transition-all"
              autoFocus
            />
          </div>
          <motion.button
            whileHover={{ scale: 1.02 }}
            whileTap={{ scale: 0.98 }}
            onClick={handleSearch}
            className="px-6 py-3.5 bg-gradient-to-r from-blue-600 to-purple-600 text-white rounded-2xl text-sm font-medium
              hover:from-blue-500 hover:to-purple-500 transition-all shadow-lg shadow-blue-500/20 flex items-center gap-2"
          >
            <Sparkles size={16} />
            Search
          </motion.button>
        </div>

        {/* Category filter */}
        <div className="flex gap-2 mt-3 flex-wrap">
          {categories.map(cat => (
            <motion.button
              key={cat}
              whileHover={{ scale: 1.03 }}
              whileTap={{ scale: 0.97 }}
              onClick={() => { setActiveCategory(cat); if (searched) handleSearch() }}
              className={`px-3 py-1.5 rounded-lg text-xs transition-all ${
                activeCategory === cat
                  ? 'bg-blue-600 text-white'
                  : 'bg-gray-800 text-gray-400 hover:text-gray-200 hover:bg-gray-700'
              }`}
            >
              {cat}
            </motion.button>
          ))}
        </div>
      </motion.div>

      {/* Results */}
      <AnimatePresence>
        {searched && (
          <motion.div
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            className="space-y-3"
          >
            <div className="text-xs text-gray-500 mb-2">
              {results.length} results for "{query}" {activeCategory !== 'All' && `in ${activeCategory}`}
            </div>

            {results.length === 0 ? (
              <motion.div
                initial={{ opacity: 0, scale: 0.95 }}
                animate={{ opacity: 1, scale: 1 }}
                className="text-center py-16"
              >
                <Search size={40} className="text-gray-600 mx-auto mb-4" />
                <div className="text-gray-400 text-sm">No search results</div>
                <div className="text-gray-600 text-xs mt-1">Try a different query or browse categories</div>
              </motion.div>
            ) : (
              results.map((r, i) => (
                <motion.div
                  key={r.id}
                  initial={{ opacity: 0, y: 10 }}
                  animate={{ opacity: 1, y: 0 }}
                  transition={{ delay: i * 0.06 }}
                  whileHover={{ x: 4 }}
                  className="bg-gray-900/80 backdrop-blur border border-gray-800/50 rounded-2xl p-5 hover:border-gray-700 transition-all cursor-pointer group"
                >
                  <div className="flex items-start gap-4">
                    <div className="w-10 h-10 rounded-xl bg-gray-800 flex items-center justify-center shrink-0 group-hover:bg-blue-500/10 transition-colors">
                      <r.icon size={18} className="text-gray-400 group-hover:text-blue-400 transition-colors" />
                    </div>
                    <div className="flex-1 min-w-0">
                      <div className="flex items-center gap-2 mb-1">
                        <h3 className="text-white font-medium text-sm group-hover:text-blue-400 transition-colors">{r.title}</h3>
                        <span className="text-[10px] px-1.5 py-0.5 bg-blue-500/10 text-blue-400 rounded-full">
                          {Math.round(r.relevance * 100)}%
                        </span>
                      </div>
                      <p className="text-gray-400 text-xs leading-relaxed mb-2">{r.content}</p>
                      <div className="flex items-center gap-2">
                        <span className="text-[10px] text-gray-600 flex items-center gap-1">
                          <FileText size={10} />
                          {r.source}
                        </span>
                        <span className="text-[10px] px-1.5 py-0.5 bg-gray-800 rounded text-gray-500">{r.category}</span>
                      </div>
                    </div>
                  </div>
                </motion.div>
              ))
            )}
          </motion.div>
        )}
      </AnimatePresence>

      {/* Empty state */}
      {!searched && (
        <motion.div
          initial={{ opacity: 0 }}
          animate={{ opacity: 1 }}
          transition={{ delay: 0.3 }}
          className="text-center py-16"
        >
          <div className="w-20 h-20 rounded-3xl bg-gradient-to-br from-blue-500/10 to-purple-500/10 flex items-center justify-center mx-auto mb-6">
            <Sparkles size={32} className="text-purple-400" />
          </div>
          <div className="text-gray-400 text-sm mb-1">AI-powered semantic search</div>
          <div className="text-gray-600 text-xs">
            Search across documentation files, architecture specs, API references, and more.
          </div>
        </motion.div>
      )}
    </div>
  )
}
