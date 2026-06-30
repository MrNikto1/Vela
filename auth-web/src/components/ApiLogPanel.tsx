import { useState } from 'react'
import { useApiLog } from '../context/ApiLogContext'

export function ApiLogPanel() {
  const { logs } = useApiLog()
  const [expanded, setExpanded] = useState<string | null>(null)

  const getStatusColor = (status?: number) => {
    if (!status) return 'text-red-400'
    if (status < 300) return 'text-green-400'
    if (status < 400) return 'text-yellow-400'
    return 'text-red-400'
  }

  const getMethodColor = (method: string) => {
    switch (method) {
      case 'GET': return 'bg-blue-900 text-blue-300'
      case 'POST': return 'bg-green-900 text-green-300'
      case 'PATCH': return 'bg-yellow-900 text-yellow-300'
      case 'DELETE': return 'bg-red-900 text-red-300'
      default: return 'bg-gray-700 text-gray-300'
    }
  }

  if (logs.length === 0) {
    return <p className="text-gray-500 text-sm text-center py-8">No API requests yet. Interact with the app to see logs.</p>
  }

  return (
    <div className="space-y-2">
      {logs.map((log) => (
        <div key={log.id} className="bg-gray-950 rounded-lg border border-gray-800 overflow-hidden">
          <button onClick={() => setExpanded(expanded === log.id ? null : log.id)} className="w-full px-4 py-3 flex items-center gap-3 text-sm text-left hover:bg-gray-900/50 transition-colors">
            <span className={`px-2 py-0.5 rounded text-xs font-mono font-bold ${getMethodColor(log.method)}`}>{log.method}</span>
            <span className="text-gray-300 font-mono truncate flex-1">{log.url}</span>
            <span className={`font-mono ${getStatusColor(log.status)}`}>{log.status || 'ERR'}</span>
            <span className="text-gray-500 text-xs font-mono">{log.duration}ms</span>
            <span className="text-gray-500 text-xs">{log.timestamp.toLocaleTimeString()}</span>
          </button>
          {expanded === log.id && (
            <div className="px-4 pb-4 border-t border-gray-800 pt-3 space-y-3">
              {log.error && (
                <div>
                  <h4 className="text-xs font-semibold text-red-400 mb-1">Error</h4>
                  <pre className="bg-gray-900 rounded p-2 text-xs text-red-300 overflow-x-auto">{log.error}</pre>
                </div>
              )}
              {log.request && (
                <div>
                  <h4 className="text-xs font-semibold text-gray-400 mb-1">Request</h4>
                  <pre className="bg-gray-900 rounded p-2 text-xs text-gray-300 overflow-x-auto">{JSON.stringify(log.request, null, 2)}</pre>
                </div>
              )}
              {log.response && (
                <div>
                  <h4 className="text-xs font-semibold text-gray-400 mb-1">Response</h4>
                  <pre className="bg-gray-900 rounded p-2 text-xs text-gray-300 overflow-x-auto">{typeof log.response === 'string' ? log.response : JSON.stringify(log.response, null, 2)}</pre>
                </div>
              )}
            </div>
          )}
        </div>
      ))}
    </div>
  )
}
