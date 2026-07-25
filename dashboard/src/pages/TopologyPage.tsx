import { useEffect, useRef, useState } from 'react'

interface Node {
  id: string; type: string; label: string; status: string; x?: number; y?: number
}

interface Edge {
  source: string; target: string; type: string
}

export function TopologyPage() {
  const svgRef = useRef<HTMLDivElement>(null)
  const [filter, setFilter] = useState('all')

  const nodes: Node[] = [
    { id: 'srv-1', type: 'server', label: 'web-prod-01', status: 'online' },
    { id: 'srv-2', type: 'server', label: 'web-prod-02', status: 'online' },
    { id: 'srv-3', type: 'server', label: 'db-prod-01', status: 'online' },
    { id: 'srv-4', type: 'server', label: 'db-prod-02', status: 'degraded' },
    { id: 'srv-5', type: 'server', label: 'cache-prod-01', status: 'online' },
    { id: 'sw-1', type: 'software', label: 'nginx', status: 'online' },
    { id: 'sw-2', type: 'software', label: 'postgresql', status: 'online' },
    { id: 'sw-3', type: 'software', label: 'redis', status: 'online' },
    { id: 'svc-1', type: 'service', label: 'payment-api', status: 'online' },
    { id: 'svc-2', type: 'service', label: 'order-service', status: 'online' },
    { id: 'svc-3', type: 'service', label: 'ganesh-engine', status: 'online' },
    { id: 'ext-1', type: 'external', label: 'FIX Gateway', status: 'online' },
    { id: 'ext-2', type: 'external', label: 'Kafka Cluster', status: 'online' },
  ]

  const edges: Edge[] = [
    { source: 'srv-1', target: 'sw-1', type: 'RUNS' },
    { source: 'srv-2', target: 'sw-1', type: 'RUNS' },
    { source: 'srv-3', target: 'sw-2', type: 'RUNS' },
    { source: 'srv-5', target: 'sw-3', type: 'RUNS' },
    { source: 'sw-1', target: 'svc-1', type: 'PROVIDES' },
    { source: 'sw-1', target: 'svc-2', type: 'PROVIDES' },
    { source: 'svc-1', target: 'svc-2', type: 'CONNECTS' },
    { source: 'svc-2', target: 'sw-2', type: 'CONNECTS' },
    { source: 'svc-3', target: 'ext-1', type: 'CONNECTS' },
    { source: 'svc-3', target: 'ext-2', type: 'CONNECTS' },
    { source: 'svc-1', target: 'ext-2', type: 'CONNECTS' },
  ]

  useEffect(() => {
    if (!svgRef.current) return
    const svg = svgRef.current
    const w = svg.clientWidth
    const h = 500

    // Simple force layout simulation
    const positions: Record<string, { x: number; y: number }> = {}
    const filteredNodes = filter === 'all' ? nodes : nodes.filter(n => n.type === filter)

    filteredNodes.forEach((n, i) => {
      const angle = (2 * Math.PI * i) / filteredNodes.length
      positions[n.id] = {
        x: w / 2 + Math.cos(angle) * Math.min(w, h) * 0.35,
        y: h / 2 + Math.sin(angle) * Math.min(w, h) * 0.35,
      }
    })

    // Run 20 iterations of force simulation
    for (let iter = 0; iter < 20; iter++) {
      const forces: Record<string, { fx: number; fy: number }> = {}
      filteredNodes.forEach(n => {
        forces[n.id] = { fx: 0, fy: 0 }
        positions[n.id] = positions[n.id] || { x: w/2, y: h/2 }
      })

      // Repulsion between all nodes
      filteredNodes.forEach((a, i) => {
        filteredNodes.slice(i + 1).forEach(b => {
          const dx = positions[b.id].x - positions[a.id].x
          const dy = positions[b.id].y - positions[a.id].y
          const dist = Math.sqrt(dx * dx + dy * dy) || 1
          const force = 800 / (dist * dist)
          forces[a.id].fx -= (dx / dist) * force
          forces[a.id].fy -= (dy / dist) * force
          forces[b.id].fx += (dx / dist) * force
          forces[b.id].fy += (dy / dist) * force
        })
      })

      // Attraction along edges
      edges.forEach(e => {
        const a = positions[e.source]; const b = positions[e.target]
        if (!a || !b) return
        const dx = b.x - a.x; const dy = b.y - a.y
        const dist = Math.sqrt(dx * dx + dy * dy) || 1
        const force = (dist - 120) * 0.01
        if (forces[e.source]) {
          forces[e.source].fx += (dx / dist) * force
          forces[e.source].fy += (dy / dist) * force
        }
        if (forces[e.target]) {
          forces[e.target].fx -= (dx / dist) * force
          forces[e.target].fy -= (dy / dist) * force
        }
      })

      // Center gravity
      filteredNodes.forEach(n => {
        forces[n.id].fx += (w/2 - positions[n.id].x) * 0.01
        forces[n.id].fy += (h/2 - positions[n.id].y) * 0.01
      })

      // Apply forces
      filteredNodes.forEach(n => {
        positions[n.id].x += forces[n.id].fx * 0.5
        positions[n.id].y += forces[n.id].fy * 0.5
        positions[n.id].x = Math.max(30, Math.min(w - 30, positions[n.id].x))
        positions[n.id].y = Math.max(30, Math.min(h - 30, positions[n.id].y))
      })
    }

    // Render
    const typeColors: Record<string, string> = {
      server: '#1E88E5', software: '#00897B', service: '#7C3AED',
      api: '#F97316', external: '#06B6D4',
    }
    const statusColors: Record<string, string> = {
      online: '#43A047', degraded: '#F9A825', offline: '#E53935', unknown: '#9E9E9E',
    }

    const html = `
      <svg width="${w}" height="${h}" style="background:#0D1117;border-radius:8px">
        <defs>
          <marker id="arrow" viewBox="0 0 10 10" refX="10" refY="5" markerWidth="6" markerHeight="6" orient="auto">
            <path d="M 0 0 L 10 5 L 0 10 z" fill="#30363D"/>
          </marker>
        </defs>
        ${edges.filter(e => positions[e.source] && positions[e.target]).map(e => {
          const a = positions[e.source]; const b = positions[e.target]
          return `<line x1="${a.x}" y1="${a.y}" x2="${b.x}" y2="${b.y}"
            stroke="#30363D" stroke-width="1.5" marker-end="url(#arrow)" opacity="0.6"/>`
        }).join('')}
        ${filteredNodes.map(n => {
          const p = positions[n.id]
          const color = typeColors[n.type] || '#64748B'
          const statusColor = statusColors[n.status] || '#9E9E9E'
          const size = n.type === 'server' ? 30 : n.type === 'service' ? 24 : 20
          return `
            <circle cx="${p.x}" cy="${p.y}" r="${size/2}" fill="${color}" opacity="0.9">
              <title>${n.label} (${n.status})</title>
            </circle>
            <circle cx="${p.x}" cy="${p.y}" r="${size/2 + 2}" fill="none" stroke="${statusColor}" stroke-width="2">
              <animate attributeName="opacity" values="1;0.5;1" dur="2s" repeatCount="indefinite" />
            </circle>
            <text x="${p.x}" y="${p.y + size/2 + 14}" text-anchor="middle" fill="#8B949E" font-size="10" font-family="Inter, sans-serif">
              ${n.label.length > 16 ? n.label.slice(0, 14) + '..' : n.label}
            </text>`
        }).join('')}
      </svg>`

    svg.innerHTML = html
  }, [filter])

  return (
    <div>
      <div className="flex items-center justify-between mb-6">
        <div>
          <h1 className="text-2xl font-semibold">Topology Explorer</h1>
          <p className="text-sm text-gray-500 mt-1">Interactive force-directed graph of your infrastructure</p>
        </div>
        <div className="flex gap-2">
          {['all', 'server', 'software', 'service', 'external'].map(f => (
            <button key={f}
              onClick={() => setFilter(f)}
              className={`px-3 py-1.5 text-xs rounded-lg transition-colors ${
                filter === f ? 'bg-blue-600 text-white' : 'bg-gray-100 dark:bg-gray-800 text-gray-600 dark:text-gray-400 hover:bg-gray-200 dark:hover:bg-gray-700'
              }`}>
              {f.charAt(0).toUpperCase() + f.slice(1)}
            </button>
          ))}
        </div>
      </div>

      <div ref={svgRef} className="w-full min-h-[500px]" />

      <div className="grid grid-cols-2 md:grid-cols-4 gap-4 mt-4">
        <LegendItem color="#1E88E5" label="Servers" count={5} />
        <LegendItem color="#00897B" label="Software" count={3} />
        <LegendItem color="#7C3AED" label="Services" count={3} />
        <LegendItem color="#06B6D4" label="External" count={2} />
      </div>
    </div>
  )
}

function LegendItem({ color, label, count }: { color: string; label: string; count: number }) {
  return (
    <div className="flex items-center gap-2 bg-white dark:bg-gray-900 rounded-lg border border-gray-200 dark:border-gray-800 p-3">
      <div className="w-3 h-3 rounded-full" style={{ background: color }} />
      <span className="text-sm">{label}</span>
      <span className="text-xs text-gray-500 ml-auto">{count}</span>
    </div>
  )
}
