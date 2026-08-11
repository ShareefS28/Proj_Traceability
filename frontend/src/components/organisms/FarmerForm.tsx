import { useState, FormEvent } from 'react'
import { Button, Input } from '../atoms'
import { ThaiAddressPicker } from '../molecules'
import { useToast } from '../../lib/useToast'
import { useI18n } from '../../i18n'
import { apiClient, ApiClientError } from '../../lib/api'
import { Farmer } from '../../types/master.types'

interface Props {
  initial?: Farmer
  onSuccess: () => void
}

/**
 * FarmerForm creates a new farmer (POST /api/farmers) or edits an existing
 * one (PUT /api/farmers/:id) when `initial` is provided.
 */
export function FarmerForm({ initial, onSuccess }: Props) {
  const { t } = useI18n()
  const { showToast } = useToast()
  const isEdit = initial != null

  const [form, setForm] = useState({
    citizen_id: initial?.citizen_id ?? '',
    first_name: initial?.first_name ?? '',
    last_name: initial?.last_name ?? '',
    phone: initial?.phone ?? '',
    subdistrict_id: initial?.subdistrict_id ?? null as number | null,
  })

  const set = (key: string) => (e: React.ChangeEvent<HTMLInputElement>) =>
    setForm(f => ({ ...f, [key]: e.target.value }))

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault()
    try {
      if (isEdit) {
        // citizen_id is immutable on edit
        const { citizen_id: _cid, ...rest } = form
        void _cid
        await apiClient.put<{ data: Farmer }>(`/api/farmers/${initial!.id}`, rest)
        showToast(t.farmerUpdated, 'success')
      } else {
        await apiClient.post<{ data: Farmer }>('/api/farmers', form)
        showToast(t.farmerCreated, 'success')
      }
      onSuccess()
    } catch (err) {
      if (err instanceof ApiClientError) showToast(err.message, 'error')
    }
  }

  return (
    <form onSubmit={handleSubmit} style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 12 }}>
      <Input id="farmer-cid" label={t.citizenId} value={form.citizen_id} onChange={set('citizen_id')} required disabled={isEdit} />
      <Input id="farmer-fname" label={t.firstName} value={form.first_name} onChange={set('first_name')} required />
      <Input id="farmer-lname" label={t.lastName} value={form.last_name} onChange={set('last_name')} required />
      <Input id="farmer-phone" label={t.phone} value={form.phone} onChange={set('phone')} />
      <div style={{ gridColumn: '1/-1' }}>
        <ThaiAddressPicker
          value={form.subdistrict_id}
          onChange={id => setForm(f => ({ ...f, subdistrict_id: id }))}
          initial={initial?.subdistrict}
        />
      </div>
      <div style={{ gridColumn: '1/-1' }}>
        <Button type="submit">{isEdit ? t.save : t.create}</Button>
      </div>
    </form>
  )
}
