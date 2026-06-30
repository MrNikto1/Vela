import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { useAuth } from '../context/AuthContext'

export function TwoFASetup() {
  const { enable2FA, verify2FA } = useAuth()
  const navigate = useNavigate()
  const [step, setStep] = useState<'init' | 'show' | 'verify' | 'done'>('init')
  const [secret, setSecret] = useState('')
  const [qrCodeUrl, setQrCodeUrl] = useState('')
  const [backupCodes, setBackupCodes] = useState<string[]>([])
  const [code, setCode] = useState('')
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)

  const handleInit = async () => {
    setLoading(true)
    try {
      const res = await enable2FA()
      setSecret(res.secret)
      setQrCodeUrl(res.qrCodeUrl)
      setBackupCodes(res.backupCodes)
      setStep('show')
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to setup 2FA')
    } finally {
      setLoading(false)
    }
  }

  const handleVerify = async (e: React.FormEvent) => {
    e.preventDefault()
    setError('')
    setLoading(true)
    try {
      await verify2FA(code)
      setStep('done')
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Invalid code')
    } finally {
      setLoading(false)
    }
  }

  const copyBackupCodes = () => {
    navigator.clipboard.writeText(backupCodes.join('\n'))
  }

  if (step === 'done') {
    return (
      <div className="space-y-6 max-w-lg mx-auto">
        <div className="card text-center">
          <div className="text-green-400 text-5xl mb-4">✓</div>
          <h1 className="text-2xl font-bold mb-2">2FA Enabled</h1>
          <p className="text-gray-400 mb-4">Two-factor authentication is now active on your account.</p>
          <button onClick={() => navigate('/')} className="btn-primary">Go to Dashboard</button>
        </div>
      </div>
    )
  }

  return (
    <div className="space-y-6 max-w-lg mx-auto">
      <h1 className="text-2xl font-bold">Setup Two-Factor Authentication</h1>

      {step === 'init' && (
        <div className="card text-center">
          <p className="text-gray-300 mb-4">Enable 2FA using an authenticator app like Google Authenticator or Authy.</p>
          <button onClick={handleInit} className="btn-primary" disabled={loading}>{loading ? 'Generating...' : 'Get Started'}</button>
        </div>
      )}

      {step === 'show' && (
        <div className="card space-y-4">
          <h2 className="text-lg font-semibold">Step 1: Scan QR Code</h2>
          <p className="text-sm text-gray-400">Open your authenticator app and scan this QR code:</p>
          <div className="bg-white p-4 rounded-lg inline-block">
            <img src={`https://api.qrserver.com/v1/create-qr-code/?size=200x200&data=${encodeURIComponent(qrCodeUrl)}`} alt="QR Code" className="w-48 h-48" />
          </div>
          <p className="text-sm text-gray-400">Or enter this secret manually:</p>
          <code className="bg-gray-800 px-3 py-1 rounded text-sm font-mono">{secret}</code>

          <div className="pt-4 border-t border-gray-800">
            <h2 className="text-lg font-semibold mb-2">Backup Codes</h2>
            <p className="text-sm text-gray-400 mb-2">Save these codes — they can be used if you lose access to your authenticator.</p>
            <div className="bg-gray-950 rounded p-3 font-mono text-sm grid grid-cols-2 gap-1">
              {backupCodes.map((c) => <span key={c} className="text-gray-300">{c}</span>)}
            </div>
            <button onClick={copyBackupCodes} className="btn-secondary text-sm mt-2">Copy All</button>
          </div>

          <button onClick={() => setStep('verify')} className="btn-primary w-full">Next: Verify</button>
        </div>
      )}

      {step === 'verify' && (
        <div className="card">
          <h2 className="text-lg font-semibold mb-4">Step 2: Verify Code</h2>
          <form onSubmit={handleVerify} className="space-y-4">
            <div>
              <label className="label">6-digit code from authenticator</label>
              <input type="text" className="input-field text-center text-2xl tracking-widest font-mono" value={code} onChange={(e) => setCode(e.target.value.replace(/\D/g, '').slice(0, 6))} placeholder="000000" maxLength={6} required />
            </div>
            {error && <p className="text-red-400 text-sm">{error}</p>}
            <button type="submit" className="btn-primary w-full" disabled={loading}>{loading ? 'Verifying...' : 'Verify'}</button>
          </form>
        </div>
      )}
    </div>
  )
}
