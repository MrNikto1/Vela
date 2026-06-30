type LogEntry = {
  id: string
  timestamp: Date
  method: string
  url: string
  status?: number
  request?: Record<string, unknown>
  response?: Record<string, unknown> | string
  duration: number
  error?: string
}

interface ApiLogContextType {
  logs: LogEntry[]
  addLog: (entry: Omit<LogEntry, 'id' | 'timestamp'>) => void
  clearLogs: () => void
}

import { createContext, useContext, useState, useCallback } from 'react'

const ApiLogContext = createContext<ApiLogContextType | null>(null)

export function ApiLogProvider({ children }: { children: React.ReactNode }) {
  const [logs, setLogs] = useState<LogEntry[]>([])

  const addLog = useCallback((entry: Omit<LogEntry, 'id' | 'timestamp'>) => {
    setLogs((prev) => [
      { ...entry, id: crypto.randomUUID(), timestamp: new Date() },
      ...prev,
    ])
  }, [])

  const clearLogs = useCallback(() => setLogs([]), [])

  return (
    <ApiLogContext.Provider value={{ logs, addLog, clearLogs }}>
      {children}
    </ApiLogContext.Provider>
  )
}

export function useApiLog() {
  const ctx = useContext(ApiLogContext)
  if (!ctx) throw new Error('useApiLog must be used within ApiLogProvider')
  return ctx
}
