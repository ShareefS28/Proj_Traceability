import { useState, useEffect, useCallback } from 'react'
import { apiClient, ApiClientError } from './api'
import { Farm, FarmEvent, FarmSnapshot, ApprovalRequest } from '../types/master.types'
import { useToast } from './useToast'

interface UseFarmDetailResult {
  farm: Farm | null
  events: FarmEvent[]
  snapshots: FarmSnapshot[]
  approvals: ApprovalRequest[]
  loading: boolean
  reload: () => Promise<void>
  reloadFarm: () => Promise<void>
}

/**
 * useFarmDetail loads the farm and its related events, snapshots, and
 * approvals in parallel. Any API failure surfaces via toast; no silent
 * catches. Exposes:
 *  - `reload()` for full refresh after status changes / events
 *  - `reloadFarm()` for cheap refresh after geometry updates
 */
export function useFarmDetail(id: string | undefined): UseFarmDetailResult {
  const [farm, setFarm] = useState<Farm | null>(null)
  const [events, setEvents] = useState<FarmEvent[]>([])
  const [snapshots, setSnapshots] = useState<FarmSnapshot[]>([])
  const [approvals, setApprovals] = useState<ApprovalRequest[]>([])
  const [loading, setLoading] = useState(true)
  const { showToast } = useToast()

  const handleError = useCallback((err: unknown) => {
    if (err instanceof ApiClientError) showToast(err.message, 'error')
  }, [showToast])

  const reloadFarm = useCallback(async () => {
    if (!id) return
    try {
      const res = await apiClient.get<{ data: Farm }>(`/api/farms/${id}`)
      setFarm(res.data)
    } catch (err) {
      handleError(err)
    }
  }, [id, handleError])

  const reload = useCallback(async () => {
    if (!id) return
    setLoading(true)
    try {
      const [f, e, s, a] = await Promise.all([
        apiClient.get<{ data: Farm }>(`/api/farms/${id}`),
        apiClient.get<{ data: FarmEvent[] }>(`/api/farms/${id}/events`),
        apiClient.get<{ data: FarmSnapshot[] }>(`/api/farms/${id}/snapshots`),
        apiClient.get<{ data: ApprovalRequest[] }>(`/api/farms/${id}/approvals`),
      ])
      setFarm(f.data)
      setEvents(e.data ?? [])
      setSnapshots(s.data ?? [])
      setApprovals(a.data ?? [])
    } catch (err) {
      handleError(err)
    } finally {
      setLoading(false)
    }
  }, [id, handleError])

  useEffect(() => { reload() }, [reload])

  return { farm, events, snapshots, approvals, loading, reload, reloadFarm }
}
