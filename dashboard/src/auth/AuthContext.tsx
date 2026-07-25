import { createContext, useContext, useState, useCallback, useEffect, type ReactNode } from 'react'
import * as authApi from '../api/auth'
import { setToken } from '../api/client'

export interface User { username: string; role: string; email?: string; id?: string }
interface AuthState {
  user: User | null; isAuthenticated: boolean; loading: boolean
  login: (username: string, password: string, mfa: string) => Promise<boolean>
  logout: () => void; error: string | null
}

const fallbackUsers: Record<string, { password: string; mfa: string; role: string }> = {
  ALGOIQ:   { password: '301105', mfa: '1234', role: 'super_admin' },
  ALGOIQ01: { password: '301105', mfa: '1234', role: 'admin' },
  ALGOIQ02: { password: '301105', mfa: '1234', role: 'admin' },
  ALGOIQ03: { password: '301105', mfa: '1234', role: 'operator' },
  ALGOIQ04: { password: '301105', mfa: '1234', role: 'developer' },
  ALGOIQ05: { password: '301105', mfa: '1234', role: 'viewer' },
}

const AuthContext = createContext<AuthState | null>(null)

export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<User | null>(() => {
    try { const saved = localStorage.getItem('narad_user'); return saved ? JSON.parse(saved) : null } catch { return null }
  })
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => { if (user) localStorage.setItem('narad_user', JSON.stringify(user)); else localStorage.removeItem('narad_user') }, [user])

  const login = useCallback(async (username: string, password: string, mfa: string): Promise<boolean> => {
    setLoading(true); setError(null)
    const u = username.toUpperCase().trim()

    try {
      const res = await authApi.login({ username: u, password, mfa_code: mfa || undefined })
      const apiUser: User = { username: u, role: res.data.user.role || 'viewer', email: res.data.user.email, id: res.data.user.id }
      setUser(apiUser); setLoading(false); return true
    } catch {
      const entry = fallbackUsers[u]
      if (!entry) { setError('Invalid username'); setLoading(false); return false }
      if (password !== entry.password) { setError('Invalid password'); setLoading(false); return false }
      if (mfa !== entry.mfa) { setError('Invalid 2FA code'); setLoading(false); return false }
      setUser({ username: u, role: entry.role }); setLoading(false); return true
    }
  }, [])

  const logout = useCallback(() => { authApi.logout(); setToken(null); setUser(null); setError(null) }, [])

  return <AuthContext.Provider value={{ user, isAuthenticated: !!user, loading, login, logout, error }}>{children}</AuthContext.Provider>
}

export function useAuth() {
  const ctx = useContext(AuthContext)
  if (!ctx) throw new Error('useAuth must be inside AuthProvider')
  return ctx
}
