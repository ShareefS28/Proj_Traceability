import { useState, FormEvent } from 'react'
import { Button, Input } from '../atoms'
import { useToast } from '../../lib/useToast'
import { useI18n } from '../../i18n'
import { apiClient, ApiClientError, getErrorKey } from '../../lib/api'
import { Role, ApiResponse } from '../../types/auth.types'

interface RoleFormProps {
  onSuccess: () => void
}

/**
 * RoleForm creates a new role. Only handles create — role permissions are
 * edited by the PermissionEditor organism, and there is currently no backend
 * endpoint to update role name/description.
 */
export function RoleForm({ onSuccess }: RoleFormProps) {
  const { t } = useI18n()
  const { showToast } = useToast()
  const [name, setName] = useState('')
  const [description, setDescription] = useState('')

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault()
    try {
      await apiClient.post<ApiResponse<Role>>('/api/roles', { name, description })
      showToast(t.roleCreated, 'success')
      onSuccess()
    } catch (err) {
      if (err instanceof ApiClientError) {
        showToast(t[getErrorKey(err.code) as keyof typeof t] || err.message, 'error')
      }
    }
  }

  return (
    <form onSubmit={handleSubmit} style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
      <Input id="role-name" label={t.roleName} value={name} onChange={e => setName(e.target.value)} required />
      <Input id="role-desc" label={t.description} value={description} onChange={e => setDescription(e.target.value)} />
      <Button type="submit">{t.create}</Button>
    </form>
  )
}
