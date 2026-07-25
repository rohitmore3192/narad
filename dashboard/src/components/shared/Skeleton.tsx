export function Skeleton({ className = '' }: { className?: string }) {
  return <div className={`animate-pulse bg-white/5 rounded-lg ${className}`} />
}

export function SkeletonCard() {
  return (
    <div className="glass-card p-4 space-y-3">
      <div className="flex items-center gap-2"><Skeleton className="w-4 h-4 rounded" /><Skeleton className="w-20 h-3" /></div>
      <Skeleton className="w-16 h-7" />
    </div>
  )
}

export function SkeletonTable({ rows = 5, cols = 6 }: { rows?: number; cols?: number }) {
  return (
    <div className="space-y-0">
      <div className="flex gap-3 p-3 border-b border-white/5">{Array.from({ length: cols }).map((_, i) => <Skeleton key={i} className="w-16 h-3" />)}</div>
      {Array.from({ length: rows }).map((_, i) => (
        <div key={i} className="flex gap-3 p-3 border-b border-white/[0.02]">{Array.from({ length: cols }).map((_, j) => <Skeleton key={j} className={`${j === 0 ? 'w-28' : 'w-16'} h-3`} />)}</div>
      ))}
    </div>
  )
}

export function SkeletonLine({ width = 'w-32' }: { width?: string }) {
  return <Skeleton className={`${width} h-3`} />
}
