import { useState, FormEvent } from 'react'
import { Card, Button, Modal } from '../atoms'
import { useI18n } from '../../i18n'
import { useToast } from '../../lib/useToast'
import { apiClient, ApiClientError } from '../../lib/api'
import { allowedTransitions } from '../../lib/farmStatus'

interface FarmStatusTransitionsProps {
  farmID: number
  currentStatus: string
  canUpdate: boolean
  onAddEvent: () => void
  onChanged: () => void
}

/**
 * FarmStatusTransitions shows the buttons for each valid next status of the
 * farm plus the "Add Event" trigger. Clicking a status opens a modal that
 * captures a reason, then POSTs /api/farms/:id/status.
 */
export function FarmStatusTransitions({
  farmID,
  currentStatus,
  canUpdate,
  onAddEvent,
  onChanged,
}: FarmStatusTransitionsProps) {
  const { t } = useI18n()
  const { showToast } = useToast()

  const [targetStatus, setTargetStatus] = useState<string | null>(null)
  const [reason, setReason] = useState('')

  const nextStatuses = allowedTransitions(currentStatus)

  const submit = async (e: FormEvent) => {
    e.preventDefault()
    if (!targetStatus) return
    try {
      await apiClient.post(`/api/farms/${farmID}/status`, { status: targetStatus, reason })
      showToast(t.statusChangeSubmitted, 'success')
      setTargetStatus(null)
      setReason('')
      onChanged()
    } catch (err) {
      if (err instanceof ApiClientError) showToast(err.message, 'error')
    }
  }

  // Nothing to show if the user cannot update AND no add-event button is needed.
  if (!canUpdate) return null

  return (
    <>
      <Card style={{ padding: 20, marginBottom: 20 }}>
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', flexWrap: 'wrap', gap: 12 }}>
          <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap', alignItems: 'center' }}>
            <span style={{ fontWeight: 600, marginRight: 8 }}>{t.changeStatus}:</span>
            {nextStatuses.map(s => (
              <Button key={s} variant="outline" onClick={() => setTargetStatus(s)}>{s}</Button>
            ))}
            {nextStatuses.length === 0 && (
              <span style={{ color: '#6C757D' }}>—</span>
            )}
          </div>
          <Button onClick={onAddEvent}>{t.addEvent}</Button>
        </div>
      </Card>

      <Modal
        open={targetStatus !== null}
        onClose={() => setTargetStatus(null)}
        title={`${t.changeStatus}: ${targetStatus ?? ''}`}
      >
        <form onSubmit={submit} style={{ display: 'grid', gap: 12 }}>
          <div className="form-group">
            <label htmlFor="status-reason">{t.reason}</label>
            <textarea
              id="status-reason"
              className="form-input"
              rows={3}
              value={reason}
              onChange={e => setReason(e.target.value)}
            />
          </div>
          <Button type="submit">{t.changeStatus}</Button>
        </form>
      </Modal>
    </>
  )
}
