import { useState, useEffect, useCallback } from 'react'
import { apiClient, ApiClientError } from './api'
import { useToast } from './useToast'
import { PageMeta } from '../types/master.types'

interface Options {
  initialPage?: number
  initialPerPage?: number
}

export function usePaginatedResource<T>(basePath: string, opts: Options = {}) {
  const { initialPage = 1, initialPerPage = 20 } = opts
  const [data, setData] = useState<T[]>([])
  const [meta, setMeta] = useState<PageMeta>({ total: 0, page: initialPage, per_page: initialPerPage, total_pages: 0 })
  const [loading, setLoading] = useState(true)
  const [page, setPage] = useState(initialPage)
  const [perPage, setPerPage] = useState(initialPerPage)
  const { showToast } = useToast()

  const reload = useCallback(async () => {
    setLoading(true)
    try {
      const sep = basePath.includes('?') ? '&' : '?'
      const url = `${basePath}${sep}page=${page}&per_page=${perPage}`
      const res = await apiClient.get<{ data: T[]; meta: PageMeta }>(url)
      setData(res.data ?? [])
      if (res.meta) setMeta(res.meta)
    } catch (err) {
      if (err instanceof ApiClientError) showToast(err.message, 'error')
    } finally {
      setLoading(false)
    }
  }, [basePath, page, perPage, showToast])

  useEffect(() => { reload() }, [reload])

  return { data, meta, page, perPage, loading, setPage, setPerPage, reload }
}
