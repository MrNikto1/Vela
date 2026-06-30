import { createContext, useContext, useState, useEffect, useCallback } from 'react'
import { apiClient } from '../api/client'

interface User {
  id: string
  email: string
  username: string
  displayName: string
  userType: string
  mfaEnabled: boolean
  createdAt: string
}

interface AuthContextType {
  user: User | null
  accessToken: string | null
  isAuthenticated: boolean
  isLoading: boolean
  login: (email: string, password: string) => Promise<User>
  register: (email: string, password: string, username: string, displayName: string) => Promise<User>
  logout: () => void
  refreshToken: (token: string) => Promise<void>
  changePassword: (current: string, newPass: string) => Promise<void>
  enable2FA: () => Promise<{ secret: string; qrCodeUrl: string; backupCodes: string[] }>
  verify2FA: (code: string) => Promise<void>
}

const AuthContext = createContext<AuthContextType | null>(null)

export function AuthProvider({ children }: { children: React.ReactNode }) {
  const [user, setUser] = useState<User | null>(null)
  const [accessToken, setAccessToken] = useState<string | null>(null)
  const [isLoading, setIsLoading] = useState(true)

  useEffect(() => {
    const token = localStorage.getItem('access_token')
    const storedUser = localStorage.getItem('user')
    if (token && storedUser) {
      setAccessToken(token)
      setUser(JSON.parse(storedUser))
      apiClient.setToken(token)
    }
    setIsLoading(false)
  }, [])

  const login = useCallback(async (email: string, password: string) => {
    const res = await apiClient.post<{ success: boolean; requires2FA: boolean; authenticationResult?: { accessToken: string; refreshToken: string; user: User } }>('/api/v1/auth/login', { email, password })
    if (res.requires2FA) throw new Error('2FA required')
    if (!res.authenticationResult) throw new Error('No auth result')
    const { accessToken: tok, refreshToken: _rt, user: u } = res.authenticationResult
    setAccessToken(tok)
    setUser(u)
    localStorage.setItem('access_token', tok)
    localStorage.setItem('user', JSON.stringify(u))
    apiClient.setToken(tok)
    return u
  }, [])

  const register = useCallback(async (email: string, password: string, username: string, displayName: string) => {
    const res = await apiClient.post<{ accessToken: string; refreshToken: string; user: User }>('/api/v1/auth/register', { email, password, username, displayName, userType: 'User' })
    setAccessToken(res.accessToken)
    setUser(res.user)
    localStorage.setItem('access_token', res.accessToken)
    localStorage.setItem('user', JSON.stringify(res.user))
    apiClient.setToken(res.accessToken)
    return res.user
  }, [])

  const logout = useCallback(async () => {
    try {
      await apiClient.post('/api/v1/auth/logout', {})
    } catch {}
    setUser(null)
    setAccessToken(null)
    localStorage.removeItem('access_token')
    localStorage.removeItem('user')
    apiClient.setToken(null)
  }, [])

  const refreshToken = useCallback(async (token: string) => {
    const res = await apiClient.post<{ accessToken: string; refreshToken: string; user: User }>('/api/v1/auth/refresh', { token })
    setAccessToken(res.accessToken)
    setUser(res.user)
    localStorage.setItem('access_token', res.accessToken)
    localStorage.setItem('user', JSON.stringify(res.user))
    apiClient.setToken(res.accessToken)
  }, [])

  const changePassword = useCallback(async (current: string, newPass: string) => {
    await apiClient.post('/api/v1/users/me/change-password', { currentPassword: current, newPassword: newPass })
  }, [])

  const enable2FA = useCallback(async () => {
    return apiClient.post<{ secret: string; qrCodeUrl: string; backupCodes: string[] }>('/api/v1/auth/2fa/enable', {})
  }, [])

  const verify2FA = useCallback(async (code: string) => {
    await apiClient.post('/api/v1/auth/2fa/verify', { code })
  }, [])

  return (
    <AuthContext.Provider value={{ user, accessToken, isAuthenticated: !!user, isLoading, login, register, logout, refreshToken, changePassword, enable2FA, verify2FA }}>
      {children}
    </AuthContext.Provider>
  )
}

export function useAuth() {
  const ctx = useContext(AuthContext)
  if (!ctx) throw new Error('useAuth must be used within AuthProvider')
  return ctx
}
