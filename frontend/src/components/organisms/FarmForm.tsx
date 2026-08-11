import { useState, useEffect, FormEvent } from 'react'
import { Button, Input, Select } from '../atoms'
import { ThaiAddressPicker } from '../molecules'
import { useToast } from '../../lib/useToast'
import { useI18n } from '../../i18n'
import { apiClient, ApiClientError } from '../../lib/api'
import { Farm, Farmer } from '../../types/master.types'
import { FarmDrawMap, FarmGeometry } from './FarmDrawMap'

interface Props {
  initial?: Farm
  onSuccess: () => void
}

/**
 * FarmForm creates a new farm or edits an existing one when `initial` is
 * provided. Uses FarmDrawMap for interactive polygon drawing; latitude and
 * longitude are auto-computed from the polygon centroid.
 */
export function FarmForm({ initial, onSuccess }: Props) {
  const { t } = useI18n()
  const { showToast } = useToast()
  const isEdit = initial != null

  const [form, setForm] = useState({
    gid: initial?.gid ?? '',
    farmer_id: initial ? String(initial.farmer_id) : '',
    subdistrict_id: initial?.subdistrict_id ?? null as number | null,
  })
  const [geometry, setGeometry] = useState<FarmGeometry>({
    latitude: initial?.latitude ?? undefined,
    longitude: initial?.longitude ?? undefined,
    polygon: initial?.polygon || undefined,
    area_rai: initial?.area_rai ?? undefined,
  })
  const [farmers, setFarmers] = useState<Farmer[]>([])

  useEffect(() => {
    apiClient.get<{ data: Farmer[] }>('/api/farmers')
      .then(res => setFarmers(res.data ?? []))
      .catch(err => {
        if (err instanceof ApiClientError) showToast(err.message, 'error')
      })
  }, [showToast])

  const setInput = (key: string) => (e: React.ChangeEvent<HTMLInputElement>) =>
    setForm(f => ({ ...f, [key]: e.target.value }))
  const setSelect = (key: string) => (e: React.ChangeEvent<HTMLSelectElement>) =>
    setForm(f => ({ ...f, [key]: e.target.value }))

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault()
    try {
      const payload: Record<string, unknown> = {
        area_rai: geometry.area_rai ?? 0,
        subdistrict_id: form.subdistrict_id,
      }
      if (!isEdit) {
        // farmer_id is only settable on create; gid is server-generated
        payload.farmer_id = Number(form.farmer_id)
      }
      if (geometry.latitude != null) payload.latitude = geometry.latitude
      if (geometry.longitude != null) payload.longitude = geometry.longitude
      if (geometry.polygon) payload.polygon = geometry.polygon

      if (isEdit) {
        await apiClient.put<{ data: Farm }>(`/api/farms/${initial!.id}`, payload)
        showToast(t.farmUpdated, 'success')
      } else {
        await apiClient.post<{ data: Farm }>('/api/farms', payload)
        showToast(t.farmCreated, 'success')
      }
      onSuccess()
    } catch (err) {
      if (err instanceof ApiClientError) showToast(err.message, 'error')
    }
  }

  const farmerOptions = [
    { value: '', label: t.selectFarmer },
    ...farmers.map(f => ({
      value: String(f.id),
      label: `${f.farmer_code} — ${f.first_name} ${f.last_name}`,
    })),
  ]

  const latDisplay = geometry.latitude != null ? geometry.latitude.toFixed(6) : ''
  const lngDisplay = geometry.longitude != null ? geometry.longitude.toFixed(6) : ''

  return (
    <form onSubmit={handleSubmit} style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 12 }}>
      {isEdit && (
        <Input id="farm-gid" label={t.gid} value={form.gid} onChange={setInput('gid')} disabled />
      )}
      <Select
        id="farm-farmer-id"
        label={t.farmerId}
        options={farmerOptions}
        value={form.farmer_id}
        onChange={setSelect('farmer_id')}
        required
        disabled={isEdit}
      />
      <Input id="farm-area" label={t.areaRai} value={geometry.area_rai != null ? geometry.area_rai.toFixed(2) : ''} readOnly />
      {!isEdit && <div />}

      <div style={{ gridColumn: '1/-1' }}>
        <ThaiAddressPicker
          value={form.subdistrict_id}
          onChange={id => setForm(f => ({ ...f, subdistrict_id: id }))}
          initial={initial?.subdistrict}
        />
      </div>

      <div style={{ gridColumn: '1/-1' }}>
        <label style={{ display: 'block', fontSize: 13, fontWeight: 600, marginBottom: 4 }}>{t.drawFarm}</label>
        <p style={{ fontSize: 12, color: '#6C757D', marginBottom: 8 }}>{t.mapInstructions}</p>
        <FarmDrawMap
          latitude={geometry.latitude}
          longitude={geometry.longitude}
          polygon={geometry.polygon}
          onChange={setGeometry}
          height={350}
        />
      </div>

      <Input id="farm-lat-readonly" label={t.latitude} value={latDisplay} readOnly />
      <Input id="farm-lng-readonly" label={t.longitude} value={lngDisplay} readOnly />

      <div style={{ gridColumn: '1/-1' }}>
        <Button type="submit">{isEdit ? t.save : t.create}</Button>
      </div>
    </form>
  )
}
