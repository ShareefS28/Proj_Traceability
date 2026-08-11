import { useState } from 'react'
import { Card, Button } from '../atoms'
import { FarmDrawMap, FarmGeometry } from './FarmDrawMap'
import { useI18n } from '../../i18n'
import { useToast } from '../../lib/useToast'
import { apiClient, ApiClientError } from '../../lib/api'
import { Farm } from '../../types/master.types'

interface FarmBoundaryEditorProps {
  farm: Farm
  canUpdate: boolean
  onSaved: () => void
}

/**
 * FarmBoundaryEditor shows the farm polygon on a map. Users with update
 * permission can click "Edit Boundary" to switch to draw mode, then Save
 * to PUT the new geometry, or Cancel to revert.
 */
export function FarmBoundaryEditor({ farm, canUpdate, onSaved }: FarmBoundaryEditorProps) {
  const { t } = useI18n()
  const { showToast } = useToast()
  const [editing, setEditing] = useState(false)
  const [pending, setPending] = useState<FarmGeometry>({})

  const startEdit = () => {
    setPending({
      latitude: farm.latitude ?? undefined,
      longitude: farm.longitude ?? undefined,
      polygon: farm.polygon || undefined,
    })
    setEditing(true)
  }

  const cancel = () => {
    setEditing(false)
    setPending({})
  }

  const save = async () => {
    try {
      await apiClient.put<{ data: Farm }>(`/api/farms/${farm.id}`, {
        latitude: pending.latitude ?? null,
        longitude: pending.longitude ?? null,
        polygon: pending.polygon ?? '',
      })
      showToast(t.geometryUpdated, 'success')
      setEditing(false)
      setPending({})
      onSaved()
    } catch (err) {
      if (err instanceof ApiClientError) showToast(err.message, 'error')
    }
  }

  return (
    <Card style={{ padding: 20, marginBottom: 20 }}>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 12 }}>
        <span style={{ fontWeight: 600 }}>{t.drawFarm}</span>
        {canUpdate && !editing && (
          <Button variant="outline" onClick={startEdit}>{t.editPolygon}</Button>
        )}
        {canUpdate && editing && (
          <div style={{ display: 'flex', gap: 8 }}>
            <Button variant="outline" onClick={cancel}>{t.cancelEdit}</Button>
            <Button onClick={save}>{t.saveGeometry}</Button>
          </div>
        )}
      </div>
      {editing ? (
        <>
          <p style={{ fontSize: 12, color: '#6C757D', marginBottom: 8 }}>{t.mapInstructions}</p>
          <FarmDrawMap
            latitude={pending.latitude}
            longitude={pending.longitude}
            polygon={pending.polygon}
            onChange={setPending}
            height={400}
          />
        </>
      ) : (
        <FarmDrawMap
          latitude={farm.latitude ?? undefined}
          longitude={farm.longitude ?? undefined}
          polygon={farm.polygon || undefined}
          onChange={() => { /* noop when read-only */ }}
          height={350}
          readOnly
        />
      )}
    </Card>
  )
}
