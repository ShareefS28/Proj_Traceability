import { useState, useCallback, ReactNode } from 'react'
import { ToastContext, Toast, ToastType } from '../../lib/useToast'

const TOAST_DURATION_MS = 4000
let nextId = 0

/**
 * ToastProvider renders the toast context and the toast overlay UI.
 * Consumers call `useToast().showToast(msg, type)`.
 */
export function ToastProvider({ children }: { children: ReactNode }) {
  const [toasts, setToasts] = useState<Toast[]>([])

  const showToast = useCallback((message: string, type: ToastType = 'error') => {
    const id = nextId++
    setToasts(prev => [...prev, { id, message, type }])
    setTimeout(() => setToasts(prev => prev.filter(t => t.id !== id)), TOAST_DURATION_MS)
  }, [])

  const dismiss = useCallback((id: number) => {
    setToasts(prev => prev.filter(t => t.id !== id))
  }, [])

  const iconMap: Record<ToastType, string> = { error: '✕', success: '✓', warning: '⚠' }

  return (
    <ToastContext.Provider value={{ showToast }}>
      {children}
      <div className="toast-container" role="alert" aria-live="polite">
        {toasts.map(t => (
          <div key={t.id} className={`toast toast-${t.type}`}>
            <span className="toast-icon">{iconMap[t.type]}</span>
            <span>{t.message}</span>
            <button className="toast-close" onClick={() => dismiss(t.id)} aria-label="Dismiss">×</button>
          </div>
        ))}
      </div>
    </ToastContext.Provider>
  )
}
