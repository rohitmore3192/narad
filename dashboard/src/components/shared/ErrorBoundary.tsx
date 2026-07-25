import React from 'react'

interface Props { children: React.ReactNode }
interface State { hasError: boolean; error: Error | null }

export class ErrorBoundary extends React.Component<Props, State> {
  state: State = { hasError: false, error: null }
  static getDerivedStateFromError(e: Error) { return { hasError: true, error: e } }
  render() {
    if (this.state.hasError) return (
      <div className="min-h-screen bg-[#0B1220] flex items-center justify-center">
        <div className="text-center max-w-[400px] p-10">
          <div className="text-[40px] mb-4">&#9888;</div>
          <div className="text-lg font-bold text-white mb-2">Something went wrong</div>
          <div className="text-[13px] text-gray-400 mb-4">{this.state.error?.message}</div>
          <button onClick={() => window.location.reload()} className="px-6 py-2.5 bg-blue-500 border-0 rounded-[10px] text-white text-sm cursor-pointer">Reload Page</button>
        </div>
      </div>
    )
    return this.props.children
  }
}
