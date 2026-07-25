import { useState, useEffect, useRef } from 'react'
import { useQuery } from '@tanstack/react-query'
import {
  GitBranch, Search, AlertTriangle
} from 'lucide-react'

const BASE = 'http://localhost:9099/api/v2/graph'

async function fetchJSON(path: string) {
  const token = localStorage.getItem('narad_token')
  const headers: Record<string, string> = { 'Content-Type': 'application/json' }
  if (token) headers['Authorization'] = `Bearer ${token}`
  const res = await fetch(`${BASE}${path}`, { headers })
  return res.json()
}

interface GraphNode {
  id: string; type: string; name: string; state: string; health: string
  x?: number; y?: number; vx?: number; vy?: number
}

interface GraphEdge { source: string; target: string; type: string; label: string; critical: boolean }

const typeColors: Record<string, string> = {
  server: '#3B82F6', application: '#10B981', pm2_process: '#8B5CF6',
  iis_site: '#F59E0B', tunnel: '#EC4899', database: '#06B6D4',
  redis: '#EF4444', port: '#6366F1', certificate: '#14B8A6',
  deployment: '#F97316', proxy: '#84CC16', service: '#0EA5E9',
}

function simulateForce(nodes: GraphNode[], edges: GraphEdge[], iterations: number) {
  const width = 1200; const height = 700; const centerX = width / 2; const centerY = height / 2
  const repulsion = 5000; const attraction = 0.01; const damping = 0.9

  nodes.forEach(n => { n.x = centerX + (Math.random() - 0.5) * 400; n.y = centerY + (Math.random() - 0.5) * 400 })

  for (let iter = 0; iter < iterations; iter++) {
    for (let i = 0; i < nodes.length; i++) {
      let fx = 0; let fy = 0
      for (let j = 0; j < nodes.length; j++) {
        if (i === j) continue
        const dx = (nodes[i].x || 0) - (nodes[j].x || 0)
        const dy = (nodes[i].y || 0) - (nodes[j].y || 0)
        const dist = Math.max(Math.sqrt(dx * dx + dy * dy), 1)
        const force = repulsion / (dist * dist)
        fx += (dx / dist) * force; fy += (dy / dist) * force
      }
      edges.forEach(e => {
        const source = nodes.find(n => n.id === e.source)
        const target = nodes.find(n => n.id === e.target)
        if (!source || !target) return
        if (source.id === nodes[i].id || target.id === nodes[i].id) {
          const other = source.id === nodes[i].id ? target : source
          const dx = (other.x || 0) - (nodes[i].x || 0)
          const dy = (other.y || 0) - (nodes[i].y || 0)
          const dist = Math.sqrt(dx * dx + dy * dy)
          fx += dx * attraction * dist; fy += dy * attraction * dist
        }
      })
      fx += (centerX - (nodes[i].x || 0)) * 0.001
      fy += (centerY - (nodes[i].y || 0)) * 0.001
      nodes[i].vx = ((nodes[i].vx || 0) + fx) * damping
      nodes[i].vy = ((nodes[i].vy || 0) + fy) * damping
      nodes[i].x = (nodes[i].x || 0) + (nodes[i].vx || 0)
      nodes[i].y = (nodes[i].y || 0) + (nodes[i].vy || 0)
    }
  }
}

export function KnowledgeGraphPage() {
  const [selectedNode, setSelectedNode] = useState<GraphNode | null>(null)
  const [search, setSearch] = useState('')
  const svgRef = useRef<SVGSVGElement>(null)

  const { data, isLoading } = useQuery({
    queryKey: ['knowledge-graph'],
    queryFn: async () => {
      const res = await fetchJSON('/')
      return res.data as { nodes: GraphNode[]; edges: GraphEdge[] }
    },
    refetchInterval: 30000,
  })

  const { data: impactData } = useQuery({
    queryKey: ['impact', selectedNode?.id],
    queryFn: () => selectedNode ? fetchJSON(`/impact/${selectedNode.id}`) : null,
    enabled: !!selectedNode,
  })

  const nodes = data?.nodes || []
  const edges = data?.edges || []

  useEffect(() => {
    if (nodes.length > 0) {
      simulateForce(nodes, edges, 50)
    }
  }, [data])

  const filteredNodes = search
    ? nodes.filter(n => n.name.toLowerCase().includes(search.toLowerCase()) || n.type.toLowerCase().includes(search.toLowerCase()))
    : nodes

  const impact = impactData?.data

  return (
    <div className="flex h-full">
      {/* Graph canvas */}
      <div className="flex-1 relative">
        <div className="absolute top-4 left-4 z-10 flex items-center gap-3">
          <div className="relative">
            <Search size={14} className="absolute left-3 top-1/2 -translate-y-1/2 text-gray-500" />
            <input type="text" placeholder="Search entities..." value={search} onChange={e => setSearch(e.target.value)}
              className="pl-9 pr-4 py-2 bg-gray-900/90 border border-gray-700 rounded-lg text-gray-200 text-sm w-60 focus:outline-none focus:border-blue-500" />
          </div>
          <div className="flex gap-1">
            {Object.entries(typeColors).slice(0, 6).map(([type, color]) => (
              <span key={type} className="text-[10px] px-2 py-1 rounded-full bg-gray-900/80 flex items-center gap-1">
                <span className="w-2 h-2 rounded-full" style={{ background: color }} />
                <span className="text-gray-400">{type}</span>
              </span>
            ))}
          </div>
        </div>

        {isLoading ? (
          <div className="flex items-center justify-center h-full text-gray-400">Loading knowledge graph...</div>
        ) : nodes.length === 0 ? (
          <div className="flex items-center justify-center h-full text-gray-500">
            <div className="text-center">
              <GitBranch size={48} className="mx-auto mb-3 text-gray-600" />
              <p>No entities registered in NIR</p>
              <p className="text-xs mt-1">Deploy servers and register entities to build the graph</p>
            </div>
          </div>
        ) : (
          <svg ref={svgRef} className="w-full h-full" viewBox="0 0 1200 700">
            <defs>
              <marker id="arrowhead" markerWidth="10" markerHeight="7" refX="10" refY="3.5" orient="auto">
                <polygon points="0 0, 10 3.5, 0 7" fill="#4B5563" />
              </marker>
            </defs>
            {edges.map((e, i) => (
              <line key={i} x1={nodes.find(n => n.id === e.source)?.x || 0} y1={nodes.find(n => n.id === e.source)?.y || 0}
                x2={nodes.find(n => n.id === e.target)?.x || 0} y2={nodes.find(n => n.id === e.target)?.y || 0}
                stroke={e.critical ? '#EF4444' : '#374151'} strokeWidth={e.critical ? 1.5 : 0.8}
                markerEnd={e.critical ? 'url(#arrowhead)' : ''} />
            ))}
            {filteredNodes.map(n => (
              <g key={n.id} onClick={() => setSelectedNode(n)} className="cursor-pointer">
                <circle cx={n.x || 0} cy={n.y || 0} r={8} fill={typeColors[n.type] || '#6B7280'}
                  opacity={selectedNode?.id === n.id ? 1 : 0.8} stroke={selectedNode?.id === n.id ? '#fff' : 'none'}
                  strokeWidth={selectedNode?.id === n.id ? 2 : 0} />
                <text x={(n.x || 0) + 12} y={(n.y || 0) + 4} fill="#D1D5DB" fontSize={11} fontFamily="monospace">
                  {n.name.length > 16 ? n.name.slice(0, 14) + '..' : n.name}
                </text>
              </g>
            ))}
          </svg>
        )}
      </div>

      {/* Sidebar */}
      <div className="w-80 border-l border-white/5 p-4 overflow-y-auto space-y-4">
        <h2 className="text-sm font-medium text-white flex items-center gap-2">
          <GitBranch size={16} className="text-blue-400" /> Knowledge Graph
        </h2>

        {!selectedNode ? (
          <p className="text-sm text-gray-500">Click a node to view details and impact analysis</p>
        ) : (
          <div className="space-y-4">
            <div className="glass rounded-xl border border-white/5 p-4">
              <div className="flex items-center gap-2 mb-2">
                <span className="w-3 h-3 rounded-full" style={{ background: typeColors[selectedNode.type] || '#6B7280' }} />
                <span className="text-[10px] px-1.5 py-0.5 rounded bg-gray-800 text-gray-400">{selectedNode.type}</span>
              </div>
              <h3 className="text-white font-medium">{selectedNode.name}</h3>
              <div className="text-xs text-gray-500 mt-1">State: {selectedNode.state} · Health: {selectedNode.health}</div>
              <div className="text-[10px] text-gray-600 mt-1 font-mono">{selectedNode.id.slice(0, 16)}...</div>
            </div>

            {impact && (
              <div className="glass rounded-xl border border-white/5 p-4">
                <h4 className="text-xs font-medium text-gray-400 uppercase tracking-wider mb-2">Impact Analysis</h4>
                <div className="grid grid-cols-2 gap-2 mb-3">
                  <div className="bg-gray-800/50 rounded-lg p-2 text-center">
                    <span className="text-lg font-bold text-orange-400">{impact.direct_impact?.length || 0}</span>
                    <div className="text-[10px] text-gray-500">Direct</div>
                  </div>
                  <div className="bg-gray-800/50 rounded-lg p-2 text-center">
                    <span className="text-lg font-bold text-yellow-400">{impact.indirect_impact?.length || 0}</span>
                    <div className="text-[10px] text-gray-500">Indirect</div>
                  </div>
                </div>

                {impact.critical_path && (
                  <div className="flex items-center gap-1.5 text-xs text-red-400 bg-red-500/10 rounded-lg p-2 mb-2">
                    <AlertTriangle size={12} /> Critical dependency path
                  </div>
                )}

                {impact.recommendations?.length > 0 && (
                  <div className="space-y-1">
                    {impact.recommendations.map((r: string, i: number) => (
                      <div key={i} className="text-xs text-gray-400">{r}</div>
                    ))}
                  </div>
                )}

                {impact.direct_impact?.length > 0 && (
                  <div className="mt-2">
                    <div className="text-[10px] text-gray-500 mb-1">Directly Affected:</div>
                    {impact.direct_impact.map((d: any) => (
                      <div key={d.id} className="text-xs text-gray-300 py-0.5">{d.name} ({d.type})</div>
                    ))}
                  </div>
                )}
              </div>
            )}
          </div>
        )}
      </div>
    </div>
  )
}
