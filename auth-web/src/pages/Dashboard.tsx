import { Link, useNavigate } from 'react-router-dom'
import { useState } from 'react'
import { useAuth } from '../context/AuthContext'
import { useApiLog } from '../context/ApiLogContext'
import { ApiLogPanel } from '../components/ApiLogPanel'

export function Dashboard() {
  const { user, logout, accessToken, refreshToken } = useAuth()
  const { logs, clearLogs } = useApiLog()
  const navigate = useNavigate()
  const [refreshTokenInput, setRefreshTokenInput] = useState('')

  const handleLogout = async () => {
    await logout()
    navigate('/login')
  }

  const handleRefresh = async () => {
    try {
      await refreshToken(refreshTokenInput)
      setRefreshTokenInput('')
    } catch (err) {
      alert(err instanceof Error ? err.message : 'Failed to refresh')
    }
  }

  const copyToken = () => {
    if (accessToken) navigator.clipboard.writeText(accessToken)
  }

  return (
    <div className="space-y-6">
      <h1 className="text-2xl font-bold">Dashboard</h1>

      <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
        <div className="card">
          <h2 className="text-lg font-semibold mb-3">Profile</h2>
          <div className="space-y-2 text-sm">
            <p><span className="text-gray-400">ID:</span> {user?.id}</p>
            <p><span className="text-gray-400">Email:</span> {user?.email}</p>
            <p><span className="text-gray-400">Username:</span> {user?.username}</p>
            <p><span className="text-gray-400">Display Name:</span> {user?.displayName}</p>
            <p><span className="text-gray-400">Type:</span> {user?.userType}</p>
            <p><span className="text-gray-400">2FA:</span> {user?.mfaEnabled ? <span className="text-green-400">Enabled</span> : <span className="text-yellow-400">Disabled</span>}</p>
          </div>
          <div className="mt-4 flex gap-2">
            <Link to="/profile" className="btn-secondary text-sm">Edit Profile</Link>
            {!user?.mfaEnabled && <Link to="/2fa/setup" className="btn-primary text-sm">Setup 2FA</Link>}
          </div>
        </div>

        <div className="card">
          <h2 className="text-lg font-semibold mb-3">Access Token</h2>
          <div className="bg-gray-950 rounded p-2 text-xs font-mono break-all mb-3 max-h-20 overflow-y-auto">
            {accessToken || 'No token'}
          </div>
          <div className="flex gap-2">
            <button onClick={copyToken} className="btn-secondary text-sm">Copy</button>
          </div>
          <div className="mt-4 pt-4 border-t border-gray-800">
            <label className="label">Refresh Token</label>
            <input type="text" className="input-field text-xs mb-2" value={refreshTokenInput} onChange={(e) => setRefreshTokenInput(e.target.value)} placeholder="Paste refresh token here" />
            <button onClick={handleRefresh} className="btn-primary text-sm w-full">Exchange Refresh Token</button>
          </div>
        </div>
      </div>

      <div className="card">
        <div className="flex items-center justify-between mb-3">
          <h2 className="text-lg font-semibold">API Log ({logs.length})</h2>
          <button onClick={clearLogs} className="btn-secondary text-sm">Clear</button>
        </div>
        <ApiLogPanel />
      </div>

      <button onClick={handleLogout} className="btn-danger">Sign Out</button>
    </div>
  )
}
