import { useState, useEffect, FormEvent } from 'react'
import { Button, Input, Select } from '../atoms'
import { useToast } from '../../lib/useToast'
import { useI18n } from '../../i18n'
import { apiClient, ApiClientError, getErrorKey } from '../../lib/api'
import { User, Role, ApiResponse } from '../../types/auth.types'

interface UserFormProps {
  onSuccess: () => void
}

/**
 * UserForm creates a new user account. Only handles create — editing a user's
 * role is done inline on the UsersPage via InlineSelect (there is no full
 * user-update endpoint that changes email/name/password).
 */
export function UserForm({ onSuccess }: UserFormProps) {
  const { showToast } = useToast()
  const { t } = useI18n()
  const [email, setEmail] = useState('')
  const [name, setName] = useState('')
  const [password, setPassword] = useState('')
  const [roleId, setRoleId] = useState('')
  const [roles, setRoles] = useState<Role[]>([])

  useEffect(() => {
    apiClient.get<ApiResponse<Role[]>>('/api/roles')
      .then(res => {
        setRoles(res.data)
        if (res.data.length > 0) setRoleId(String(res.data[0].id))
      })
      .catch(() => { /* user may lack roles:read; leave options empty */ })
  }, [])

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault()
    try {
      await apiClient.post<ApiResponse<User>>('/api/users', { email, name, password, role_id: Number(roleId) })
      showToast(t.userCreated, 'success')
      onSuccess()
    } catch (err) {
      if (err instanceof ApiClientError) {
        showToast(t[getErrorKey(err.code) as keyof typeof t] || err.message, 'error')
      }
    }
  }

  const roleOptions = roles.map(r => ({ value: String(r.id), label: r.name }))

  return (
    <form onSubmit={handleSubmit} style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 12 }}>
      <Input id="new-email" label={t.email} type="email" value={email} onChange={e => setEmail(e.target.value)} required />
      <Input id="new-name" label={t.name} value={name} onChange={e => setName(e.target.value)} required />
      <Input id="new-password" label={t.password} type="password" value={password} onChange={e => setPassword(e.target.value)} required minLength={6} />
      <Select id="new-role" label={t.role} options={roleOptions} value={roleId} onChange={e => setRoleId(e.target.value)} />
      <div style={{ gridColumn: '1/-1', display: 'flex', gap: 8 }}>
        <Button type="submit">{t.create}</Button>
      </div>
    </form>
  )
}
