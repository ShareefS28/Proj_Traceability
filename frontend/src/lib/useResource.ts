import { useState, useEffect, useCallback } from 'react'
import { apiClient, ApiClientError } from './api'
import { useToast } from './useToast'

interface UseResourceResult<T> {
  data: T[]
  loading: boolean
  error: string | null
  reload: () => Promise<void>
}

/**
 * useResource fetches a list from a `{ data: T[] }` endpoint and manages
 * loading, error, and refresh state. Errors are surfaced via toast and stored
 * on the returned `error` field — never silently swallowed.
 *
 * @param path API path such as `/api/farmers`
 */
export function useResource<T>(path: string): UseResourceResult<T> {
  const [data, setData] = useState<T[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const { showToast } = useToast()

  const reload = useCallback(async () => {
    setLoading(true)
    setError(null)
    try {
      const res = await apiClient.get<{ data: T[] }>(path)
      setData(res.data ?? [])
    } catch (err) {
      const message = err instanceof ApiClientError ? err.message : 'Failed to load data'
      setError(message)
      showToast(message, 'error')
    } finally {
      setLoading(false)
    }
  }, [path, showToast])

  useEffect(() => {
    reload()
  }, [reload])

  return { data, loading, error, reload }
}
