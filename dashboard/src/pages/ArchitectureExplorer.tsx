import { useState } from 'react'
import { motion, AnimatePresence } from 'framer-motion'
import { ChevronRight, Server, BrainCircuit, BookOpen } from 'lucide-react'

interface ArchNode {
  id: string; label: string; icon: any; color: string; children?: ArchNode[]; detail?: { description: string; tech: string; status: string }
}

const logicalArch: ArchNode = {
  id: 'root', label: 'Architecture', icon: BookOpen, color: 'text-blue-400', children: []
}

const physicalArch: ArchNode = {
  id: 'root', label: 'Architecture', icon: Server, color: 'text-blue-400', children: []
}

const aiArch: ArchNode = {
  id: 'root', label: 'Architecture', icon: BrainCircuit, color: 'text-purple-400', children: []
}

export function ArchitectureExplorer() {
  const [activeView, setActiveView] = useState('logical')
  const [selectedNode, setSelectedNode] = useState<ArchNode | null>(null)
  const [expanded, setExpanded] = useState<Set<string>>(new Set(['root']))

  const views: Record<string, ArchNode> = { logical: logicalArch, physical: physicalArch, ai: aiArch }
  const tree = views[activeView]

  const toggleExpand = (id: string) => {
    setExpanded(prev => { const next = new Set(prev); if (next.has(id)) next.delete(id); else next.add(id); return next })
  }

  const renderNode = (node: ArchNode, depth: number = 0) => (
    <div key={node.id} className="ml-0">
      <motion.button
        onClick={() => { toggleExpand(node.id); setSelectedNode(node) }}
        whileHover={{ x: 3 }}
        className={`flex items-center gap-2 w-full text-left px-3 py-2 rounded-lg text-sm transition-all ${selectedNode?.id === node.id ? 'bg-blue-500/10 text-blue-400' : 'text-gray-300 hover:bg-gray-800/50'}`}
        style={{ paddingLeft: `${depth * 20 + 12}px` }}
      >
        {node.children && node.children.length > 0 && (
          <motion.div animate={{ rotate: expanded.has(node.id) ? 90 : 0 }} transition={{ duration: 0.15 }}>
            <ChevronRight size={14} />
          </motion.div>
        )}
        <node.icon size={16} className={node.color} />
        <span className="font-medium">{node.label}</span>
        {node.detail && <span className={`ml-auto text-[10px] px-1.5 py-0.5 rounded ${node.detail.status === 'Active' || node.detail.status === 'Online' ? 'bg-green-500/10 text-green-400' : 'bg-gray-500/10 text-gray-400'}`}>{node.detail.status}</span>}
      </motion.button>
      <AnimatePresence>
        {expanded.has(node.id) && node.children && node.children.length > 0 && (
          <motion.div initial={{ height: 0, opacity: 0 }} animate={{ height: 'auto', opacity: 1 }} exit={{ height: 0, opacity: 0 }} transition={{ duration: 0.2 }} className="overflow-hidden">
            {node.children.map(child => renderNode(child, depth + 1))}
          </motion.div>
        )}
      </AnimatePresence>
    </div>
  )

  return (
    <div className="flex h-[calc(100vh-5rem)] gap-0 bg-gray-900/80 border border-gray-800/50 rounded-2xl overflow-hidden">
      {/* Tree Panel */}
      <div className="w-96 border-r border-gray-800/50 flex flex-col">
        <div className="p-4 border-b border-gray-800/50">
          <h2 className="text-white font-bold text-sm mb-3">Architecture Explorer</h2>
          <div className="flex gap-2 flex-wrap">
            {Object.keys(views).map(v => (
              <button key={v} onClick={() => setActiveView(v)} className={`px-3 py-1.5 rounded-lg text-xs transition-all capitalize ${activeView === v ? 'bg-blue-600 text-white' : 'bg-gray-800 text-gray-400 hover:text-gray-200'}`}>{v}</button>
            ))}
          </div>
        </div>
        <div className="flex-1 overflow-y-auto p-2 space-y-0.5">
          {tree ? (
            (tree.children?.length || 0) > 0 ? renderNode(tree) : (
              <div className="text-center py-8 text-gray-500 text-sm">No architecture data available.</div>
            )
          ) : null}
        </div>
      </div>

      {/* Detail Panel */}
      <div className="flex-1 overflow-y-auto p-6">
        {selectedNode?.detail ? (
          <motion.div key={selectedNode.id} initial={{ opacity: 0, y: 8 }} animate={{ opacity: 1, y: 0 }} className="space-y-6">
            <div>
              <div className="flex items-center gap-3 mb-2">
                <selectedNode.icon size={24} className={selectedNode.color} />
                <h2 className="text-xl font-bold text-white">{selectedNode.label}</h2>
              </div>
              <p className="text-gray-400 text-sm">{selectedNode.detail.description}</p>
            </div>
            <div className="grid grid-cols-2 gap-4">
              <div className="bg-gray-800/50 rounded-xl p-4">
                <div className="text-[10px] text-gray-500 uppercase tracking-wider mb-1">Technical Stack</div>
                <div className="text-gray-300 text-sm">{selectedNode.detail.tech}</div>
              </div>
              <div className="bg-gray-800/50 rounded-xl p-4">
                <div className="text-[10px] text-gray-500 uppercase tracking-wider mb-1">Status</div>
                <span className={`text-sm font-medium ${selectedNode.detail.status === 'Active' || selectedNode.detail.status === 'Online' ? 'text-green-400' : 'text-gray-400'}`}>{selectedNode.detail.status}</span>
              </div>
              <div className="bg-gray-800/50 rounded-xl p-4">
                <div className="text-[10px] text-gray-500 uppercase tracking-wider mb-1">Related Documentation</div>
                <div className="text-blue-400 text-sm hover:underline cursor-pointer">View full docs →</div>
              </div>
              <div className="bg-gray-800/50 rounded-xl p-4">
                <div className="text-[10px] text-gray-500 uppercase tracking-wider mb-1">AI Monitored By</div>
                <div className="text-purple-400 text-sm">Narad Sentinel • Dependency Analyzer</div>
              </div>
            </div>
          </motion.div>
        ) : (
          <div className="flex items-center justify-center h-full text-gray-500 text-sm">Select a node to view details</div>
        )}
      </div>
    </div>
  )
}
