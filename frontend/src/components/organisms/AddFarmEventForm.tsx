import { useState, FormEvent } from 'react'
import { Button } from '../atoms'
import { useI18n } from '../../i18n'
import { useToast } from '../../lib/useToast'
import { apiClient, ApiClientError } from '../../lib/api'
import { FarmEvent } from '../../types/master.types'

const EVENT_TYPES = [
  'polygon_updated',
  'owner_changed',
  'land_use_changed',
  'replanting',
  'new_planting',
  'title_deed_updated',
  'other',
] as const

interface AddFarmEventFormProps {
  farmID: number
  onSuccess: () => void
}

/**
 * AddFarmEventForm is the create-event form typically rendered inside a
 * Modal on the Farm detail page. On submit it POSTs /api/farms/:id/events.
 */
export function AddFarmEventForm({ farmID, onSuccess }: AddFarmEventFormProps) {
  const { t } = useI18n()
  const { showToast } = useToast()
  const [eventType, setEventType] = useState<string>(EVENT_TYPES[0])
  const [description, setDescription] = useState('')

  const submit = async (e: FormEvent) => {
    e.preventDefault()
    try {
      await apiClient.post<{ data: FarmEvent }>(`/api/farms/${farmID}/events`, {
        event_type: eventType,
        description,
      })
      showToast(t.eventAdded, 'success')
      setEventType(EVENT_TYPES[0])
      setDescription('')
      onSuccess()
    } catch (err) {
      if (err instanceof ApiClientError) showToast(err.message, 'error')
    }
  }

  return (
    <form onSubmit={submit} style={{ display: 'grid', gap: 12 }}>
      <div className="form-group">
        <label htmlFor="event-type">{t.eventType}</label>
        <select
          id="event-type"
          className="form-input"
          value={eventType}
          onChange={e => setEventType(e.target.value)}
        >
          {EVENT_TYPES.map(et => <option key={et} value={et}>{et}</option>)}
        </select>
      </div>
      <div className="form-group">
        <label htmlFor="event-description">{t.description}</label>
        <textarea
          id="event-description"
          className="form-input"
          rows={3}
          value={description}
          onChange={e => setDescription(e.target.value)}
        />
      </div>
      <Button type="submit">{t.create}</Button>
    </form>
  )
}
