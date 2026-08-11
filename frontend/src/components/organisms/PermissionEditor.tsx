import { useState, useEffect } from 'react'
import { Button, Card, Checkbox } from '../atoms'
import { useToast } from '../../lib/useToast'
import { useI18n } from '../../i18n'
import { apiClient, ApiClientError } from '../../lib/api'
import { Role, Permission, ApiResponse } from '../../types/auth.types'

interface PermissionEditorProps {
  role: Role
  allPermissions: Permission[]
  onSaved: () => void
}

export function PermissionEditor({ role, allPermissions, onSaved }: PermissionEditorProps) {
  const { t } = useI18n()
  const { showToast } = useToast()
  const [selected, setSelected] = useState<Set<number>>(new Set())

  useEffect(() => {
    setSelected(new Set(role.permissions?.map(p => p.id) ?? []))
  }, [role])

  const toggle = (id: number) => {
    setSelected(prev => {
      const next = new Set(prev)
      if (next.has(id)) next.delete(id)
      else next.add(id)
      return next
    })
  }

  const handleSave = async () => {
    try {
      await apiClient.put<ApiResponse<Role>>(`/api/roles/${role.id}/permissions`, { permission_ids: Array.from(selected) })
      showToast(t.permissionsSaved, 'success')
      onSaved()
    } catch (err) {
      if (err instanceof ApiClientError) showToast(err.message, 'error')
    }
  }

  // Group by module
  const grouped = allPermissions.reduce<Record<string, Permission[]>>((acc, p) => {
    if (!acc[p.module]) acc[p.module] = []
    acc[p.module].push(p)
    return acc
  }, {})

  return (
    <Card>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 16 }}>
        <h3>{t.permissions}: {role.name}</h3>
        <Button onClick={handleSave}>{t.savePermissions}</Button>
      </div>
      <div style={{ maxHeight: 500, overflow: 'auto' }}>
        {Object.entries(grouped).map(([module, perms]) => (
          <div key={module} style={{ marginBottom: 16 }}>
            <strong style={{ display: 'block', marginBottom: 6, color: '#1B5E20' }}>{module}</strong>
            <div style={{ display: 'flex', flexWrap: 'wrap', gap: 8 }}>
              {perms.map(p => (
                <Checkbox key={p.id} label={p.action} checked={selected.has(p.id)} onChange={() => toggle(p.id)} />
              ))}
            </div>
          </div>
        ))}
      </div>
    </Card>
  )
}
