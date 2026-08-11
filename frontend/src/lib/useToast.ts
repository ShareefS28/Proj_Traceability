import { createContext, useContext } from 'react'

export type ToastType = 'error' | 'success' | 'warning'

export interface Toast {
  id: number
  message: string
  type: ToastType
}

export interface ToastContextValue {
  showToast: (message: string, type?: ToastType) => void
}

/**
 * ToastContext is provided by `ToastProvider` (organism) and consumed by
 * `useToast()` throughout the app.
 */
export const ToastContext = createContext<ToastContextValue | undefined>(undefined)

/**
 * useToast returns the toast dispatcher. Must be used inside a ToastProvider.
 */
export function useToast(): ToastContextValue {
  const ctx = useContext(ToastContext)
  if (ctx === undefined) {
    throw new Error('useToast must be used within a ToastProvider')
  }
  return ctx
}
