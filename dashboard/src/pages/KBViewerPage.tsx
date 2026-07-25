import { useState, useMemo } from 'react'
import { motion, AnimatePresence } from 'framer-motion'
import ReactMarkdown from 'react-markdown'
import remarkGfm from 'remark-gfm'
import {
  FolderOpen, Folder, FileText, Search, ChevronRight,
  BookOpen, ExternalLink, Maximize2, Minimize2, Sparkles
} from 'lucide-react'
import { kbData, type KBFolder, type KBFile } from '../data/kbData'

function FileTree({ folders, onSelect, activePath, expanded, toggleExpand, searchQuery }: {
  folders: KBFolder[]
  onSelect: (file: KBFile) => void
  activePath: string
  expanded: Set<string>
  toggleExpand: (path: string) => void
  searchQuery: string
}) {
  const filterFolders = (folders: KBFolder[]): KBFolder[] => {
    if (!searchQuery) return folders
    return folders.map(f => ({
      ...f,
      files: f.files?.filter(file =>
        file.name.toLowerCase().includes(searchQuery.toLowerCase()) ||
        file.content.toLowerCase().includes(searchQuery.toLowerCase())
      ),
      folders: f.folders ? filterFolders(f.folders) : [],
    })).filter(f => (f.files && f.files.length > 0) || (f.folders && f.folders.length > 0))
  }

  const filtered = useMemo(() => filterFolders(folders), [folders, searchQuery])

  return (
    <div className="space-y-0.5">
      {filtered.map(folder => (
        <div key={folder.path}>
          <button
            onClick={() => toggleExpand(folder.path)}
            className="flex items-center gap-1.5 w-full text-left px-2 py-1.5 rounded-lg text-xs text-gray-400 hover:text-white hover:bg-gray-800/50 transition-all"
          >
            <motion.div animate={{ rotate: expanded.has(folder.path) ? 90 : 0 }} transition={{ duration: 0.15 }}>
              <ChevronRight size={12} />
            </motion.div>
            {expanded.has(folder.path) ? <FolderOpen size={14} className="text-yellow-500" /> : <Folder size={14} className="text-gray-500" />}
            <span className="font-medium">{folder.name}</span>
            <span className="text-gray-600 ml-auto">{folder.files?.length || 0}</span>
          </button>
          <AnimatePresence>
            {expanded.has(folder.path) && (
              <motion.div
                initial={{ height: 0, opacity: 0 }}
                animate={{ height: 'auto', opacity: 1 }}
                exit={{ height: 0, opacity: 0 }}
                transition={{ duration: 0.2 }}
                className="ml-3 overflow-hidden"
              >
                {folder.files?.map(file => (
                  <button
                    key={file.path}
                    onClick={() => onSelect(file)}
                    className={`flex items-center gap-2 w-full text-left px-2 py-1.5 rounded-lg text-xs transition-all ${
                      activePath === file.path
                        ? 'bg-blue-500/10 text-blue-400 font-medium'
                        : 'text-gray-400 hover:text-gray-200 hover:bg-gray-800/30'
                    }`}
                  >
                    <FileText size={13} className={activePath === file.path ? 'text-blue-400' : 'text-gray-500'} />
                    <span className="truncate">{file.name.replace('.md', '')}</span>
                    <span className={`text-[9px] px-1 rounded ml-auto ${
                      file.status === 'Approved' ? 'bg-green-500/10 text-green-400' :
                      file.status === 'Review' ? 'bg-yellow-500/10 text-yellow-400' :
                      'bg-gray-500/10 text-gray-500'
                    }`}>{file.status}</span>
                  </button>
                ))}
                {folder.folders && <FileTree folders={folder.folders} onSelect={onSelect} activePath={activePath} expanded={expanded} toggleExpand={toggleExpand} searchQuery={searchQuery} />}
              </motion.div>
            )}
          </AnimatePresence>
        </div>
      ))}
    </div>
  )
}

export function KBViewerPage() {
  const [activeFile, setActiveFile] = useState<KBFile | null>(null)
  const [expanded, setExpanded] = useState<Set<string>>(new Set(['00_Project', '01_ProductVision', '22_SprintPlanning', '09_Architecture']))
  const [searchQuery, setSearchQuery] = useState('')
  const [fullscreen, setFullscreen] = useState(false)

  const toggleExpand = (path: string) => {
    setExpanded(prev => {
      const next = new Set(prev)
      if (next.has(path)) next.delete(path)
      else next.add(path)
      return next
    })
  }

  const openInNewWindow = () => {
    const win = window.open('/kb', '_blank', 'width=1200,height=800')
    win?.focus()
  }

  return (
    <div className={`${fullscreen ? 'fixed inset-0 z-50 bg-gray-950 p-4' : 'h-[calc(100vh-8rem)]'}`}>
      <div className="flex h-full gap-0 bg-gray-900/80 backdrop-blur border border-gray-800/50 rounded-2xl overflow-hidden">
        {/* Sidebar */}
        <div className="w-72 shrink-0 border-r border-gray-800/50 flex flex-col">
          {/* Header */}
          <div className="p-4 border-b border-gray-800/50">
            <div className="flex items-center justify-between mb-3">
              <h1 className="text-white font-bold text-sm flex items-center gap-2">
                <BookOpen size={16} className="text-blue-400" />
                Knowledge Base
              </h1>
              <div className="flex items-center gap-1">
                <button onClick={openInNewWindow} className="p-1.5 rounded-lg hover:bg-gray-800 text-gray-500 hover:text-gray-300" title="Open in new window">
                  <ExternalLink size={13} />
                </button>
                <button onClick={() => setFullscreen(!fullscreen)} className="p-1.5 rounded-lg hover:bg-gray-800 text-gray-500 hover:text-gray-300" title={fullscreen ? 'Exit fullscreen' : 'Fullscreen'}>
                  {fullscreen ? <Minimize2 size={13} /> : <Maximize2 size={13} />}
                </button>
              </div>
            </div>
            <div className="relative">
              <Search size={13} className="absolute left-3 top-1/2 -translate-y-1/2 text-gray-500" />
              <input
                value={searchQuery}
                onChange={e => setSearchQuery(e.target.value)}
                placeholder="Search documents..."
                className="w-full pl-8 pr-3 py-2 bg-gray-800 border border-gray-700 rounded-lg text-white text-xs
                  placeholder-gray-500 focus:outline-none focus:border-blue-500 transition-all"
              />
            </div>
          </div>

          {/* File Tree */}
          <div className="flex-1 overflow-y-auto p-2">
            <FileTree
              folders={kbData}
              onSelect={setActiveFile}
              activePath={activeFile?.path || ''}
              expanded={expanded}
              toggleExpand={toggleExpand}
              searchQuery={searchQuery}
            />
          </div>

          {/* Stats */}
          <div className="p-3 border-t border-gray-800/50">
            <div className="text-[10px] text-gray-600 flex items-center justify-between">
              <span>138 documents</span>
              <span>10 folders</span>
              <span className="flex items-center gap-1"><Sparkles size={10} /> AI indexed</span>
            </div>
          </div>
        </div>

        {/* Content */}
        <div className="flex-1 overflow-y-auto">
          {activeFile ? (
            <motion.div
              key={activeFile.path}
              initial={{ opacity: 0, y: 8 }}
              animate={{ opacity: 1, y: 0 }}
              transition={{ duration: 0.2 }}
              className="p-6"
            >
              {/* Breadcrumb */}
              <div className="flex items-center gap-2 text-xs text-gray-500 mb-4">
                <BookOpen size={12} />
                {activeFile.path.split('/').map((part, i, arr) => (
                  <span key={i} className="flex items-center gap-1">
                    {i > 0 && <span>/</span>}
                    <span className={i === arr.length - 1 ? 'text-gray-300' : ''}>{part}</span>
                  </span>
                ))}
                <span className={`ml-2 px-1.5 py-0.5 rounded text-[9px] ${
                  activeFile.status === 'Approved' ? 'bg-green-500/10 text-green-400' :
                  activeFile.status === 'Review' ? 'bg-yellow-500/10 text-yellow-400' : 'bg-gray-500/10 text-gray-500'
                }`}>{activeFile.status}</span>
              </div>

              {/* Markdown Content */}
              <div className="prose prose-invert prose-sm max-w-none
                prose-headings:text-white prose-headings:font-semibold
                prose-h1:text-2xl prose-h1:mb-6 prose-h1:pb-2 prose-h1:border-b prose-h1:border-gray-800
                prose-h2:text-lg prose-h2:mt-8 prose-h2:mb-4
                prose-h3:text-base prose-h3:mt-6 prose-h3:mb-3
                prose-p:text-gray-300 prose-p:leading-relaxed prose-p:my-3
                prose-strong:text-white prose-strong:font-semibold
                prose-code:text-purple-400 prose-code:bg-gray-800 prose-code:px-1.5 prose-code:py-0.5 prose-code:rounded-md prose-code:text-xs
                prose-pre:bg-gray-950 prose-pre:border prose-pre:border-gray-800 prose-pre:rounded-xl
                prose-table:text-xs prose-table:border-collapse
                prose-th:bg-gray-800 prose-th:text-gray-300 prose-th:font-medium prose-th:px-3 prose-th:py-2 prose-th:border prose-th:border-gray-700
                prose-td:px-3 prose-td:py-2 prose-td:border prose-td:border-gray-800 prose-td:text-gray-400
                prose-li:text-gray-300 prose-li:my-1
                prose-blockquote:border-l-blue-500 prose-blockquote:bg-gray-800/30 prose-blockquote:py-2 prose-blockquote:px-4 prose-blockquote:rounded-r-lg
                prose-hr:border-gray-800
                prose-a:text-blue-400 prose-a:no-underline hover:prose-a:underline
              ">
                <ReactMarkdown remarkPlugins={[remarkGfm]}>
                  {activeFile.content}
                </ReactMarkdown>
              </div>
            </motion.div>
          ) : (
            <motion.div
              initial={{ opacity: 0 }}
              animate={{ opacity: 1 }}
              className="flex items-center justify-center h-full"
            >
              <div className="text-center">
                <div className="w-16 h-16 rounded-2xl bg-gradient-to-br from-blue-500/10 to-purple-500/10 flex items-center justify-center mx-auto mb-4">
                  <BookOpen size={28} className="text-gray-500" />
                </div>
                <div className="text-gray-400 text-sm">Select a document to view</div>
                <div className="text-gray-600 text-xs mt-1">138 documents • 10 folders • AI-indexed</div>
              </div>
            </motion.div>
          )}
        </div>
      </div>
    </div>
  )
}
