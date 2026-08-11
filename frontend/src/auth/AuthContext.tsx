import { createContext, useContext, useState, useEffect, useCallback, ReactNode } from 'react'
import { User, ApiResponse } from '../types/auth.types'
import { apiClient, ApiClientError } from '../lib/api'

interface AuthContextType {
  user: User | null
  permissions: string[]
  loading: boolean
  login: (email: string, password: string) => Promise<{ code: string; message: string } | null>
  logout: () => void
  hasPermission: (module: string, action: string) => boolean
}

const AuthContext = createContext<AuthContextType | undefined>(undefined)

interface LoginResponse {
  data: {
    user: User
  }
}

export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<User | null>(null)
  const [permissions, setPermissions] = useState<string[]>([])
  const [loading, setLoading] = useState(true)

  const clearSession = useCallback(() => {
    setUser(null)
    setPermissions([])
  }, [])

  // Extract permissions from user's role
  const extractPermissions = (u: User): string[] => {
    if (!u.role?.permissions) return []
    return u.role.permissions.map(p => `${p.module}:${p.action}`)
  }

  // Initial session check - try to hit /me with existing cookie
  useEffect(() => {
    apiClient.get<ApiResponse<User>>('/api/me')
      .then(res => {
        setUser(res.data)
        setPermissions(extractPermissions(res.data))
      })
      .catch(() => clearSession())
      .finally(() => setLoading(false))
  }, [clearSession])

  // Listen for session-expired from api interceptor
  useEffect(() => {
    const handler = () => clearSession()
    window.addEventListener('auth:session-expired', handler)
    return () => window.removeEventListener('auth:session-expired', handler)
  }, [clearSession])

  const login = useCallback(async (email: string, password: string): Promise<{ code: string; message: string } | null> => {
    try {
      const res = await apiClient.post<LoginResponse>('/auth/login', { email, password })
      setUser(res.data.user)
      setPermissions(extractPermissions(res.data.user))
      return null
    } catch (err) {
      if (err instanceof ApiClientError) return { code: err.code, message: err.message }
      return { code: 'unknown', message: 'An unexpected error occurred' }
    }
  }, [])

  const logout = useCallback(() => {
    apiClient.post('/api/logout', {}).catch(() => {})
    clearSession()
  }, [clearSession])

  const hasPermission = useCallback((module: string, action: string): boolean => {
    const target = `${module}:${action}`
    return permissions.some(p => p === '*:*' || p === target || p === `${module}:*` || p === `*:${action}`)
  }, [permissions])

  return (
    <AuthContext.Provider value={{ user, permissions, loading, login, logout, hasPermission }}>
      {children}
    </AuthContext.Provider>
  )
}

export function useAuth(): AuthContextType {
  const context = useContext(AuthContext)
  if (context === undefined) {
    throw new Error('useAuth must be used within an AuthProvider')
  }
  return context
}
