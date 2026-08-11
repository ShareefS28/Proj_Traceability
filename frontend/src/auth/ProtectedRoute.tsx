import { ReactNode } from 'react'
import { Navigate } from 'react-router-dom'
import { useAuth } from './AuthContext'

interface ProtectedRouteProps {
  children: ReactNode
  module?: string
  action?: string
}

export function ProtectedRoute({ children, module, action }: ProtectedRouteProps) {
  const { user, loading, hasPermission } = useAuth()

  if (loading) {
    return <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'center', height: '100vh', color: '#6C757D' }}>Loading...</div>
  }

  if (!user) return <Navigate to="/login" replace />

  if (module && action && !hasPermission(module, action)) {
    return <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'center', height: '100vh', color: '#E53935' }}>Access Denied</div>
  }

  return <>{children}</>
}
