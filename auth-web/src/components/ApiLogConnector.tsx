import { useApiLog } from '../context/ApiLogContext'
import { setApiLogCallback } from '../api/client'
import { useEffect } from 'react'

export function ApiLogConnector() {
  const { addLog } = useApiLog()

  useEffect(() => {
    setApiLogCallback((entry) => {
      addLog(entry)
    })
  }, [addLog])

  return null
}
