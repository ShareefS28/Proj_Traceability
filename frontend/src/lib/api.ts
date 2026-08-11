import { ApiError } from '../types/auth.types'

class ApiClientError extends Error {
  constructor(public code: string, message: string) {
    super(message)
  }
}

export function getErrorKey(code: string): string {
  return `error.${code}`
}

let isRefreshing = false
let refreshPromise: Promise<boolean> | null = null

async function refreshAccessToken(): Promise<boolean> {
  try {
    const res = await fetch('/auth/refresh', { method: 'POST' })
    return res.ok
  } catch {
    return false
  }
}

async function request<T>(path: string, options: RequestInit = {}): Promise<T> {
  const headers: Record<string, string> = {
    'Content-Type': 'application/json',
    ...((options.headers as Record<string, string>) || {}),
  }

  const response = await fetch(path, { ...options, headers })

  if (response.status === 401 && path !== '/auth/login' && path !== '/auth/refresh') {
    // Try refresh once
    if (!isRefreshing) {
      isRefreshing = true
      refreshPromise = refreshAccessToken()
    }
    const success = await refreshPromise
    isRefreshing = false
    refreshPromise = null

    if (success) {
      // Retry original request
      const retryResponse = await fetch(path, { ...options, headers })
      if (retryResponse.ok) return retryResponse.json()
      const retryError: ApiError = await retryResponse.json()
      throw new ApiClientError(retryError.error.code, retryError.error.message)
    }

    // Refresh failed — session is dead
    window.dispatchEvent(new CustomEvent('auth:session-expired'))
    const errorBody: ApiError = await response.json()
    throw new ApiClientError(errorBody.error.code, errorBody.error.message)
  }

  if (!response.ok) {
    const errorBody: ApiError = await response.json()
    throw new ApiClientError(errorBody.error.code, errorBody.error.message)
  }

  return response.json()
}

export const apiClient = {
  get: <T>(path: string) => request<T>(path),
  post: <T>(path: string, body: unknown) => request<T>(path, { method: 'POST', body: JSON.stringify(body) }),
  put: <T>(path: string, body: unknown) => request<T>(path, { method: 'PUT', body: JSON.stringify(body) }),
  delete: <T>(path: string) => request<T>(path, { method: 'DELETE' }),
}

export { ApiClientError }
