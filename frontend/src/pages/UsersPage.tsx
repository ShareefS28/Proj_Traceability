import { useState, useEffect } from 'react'
import { useI18n } from '../i18n'
import { useAuth } from '../auth/AuthContext'
import { useResource } from '../lib/useResource'
import { DashboardLayout } from '../components/templates'
import { UserForm } from '../components/organisms'
import { Button, Badge, InlineSelect, Modal, ConfirmDialog } from '../components/atoms'
import { DataTable, PageHeader, Column } from '../components/molecules'
import { useToast } from '../lib/useToast'
import { apiClient, ApiClientError, getErrorKey } from '../lib/api'
import { User, Role, ApiResponse } from '../types/auth.types'

/**
 * UsersPage lists users and allows admins to create, update the role, and
 * delete accounts. Follows the shared list-page pattern:
 * useResource + PageHeader + DataTable + ConfirmDialog.
 *
 * Role editing is done inline (single field) rather than opening a modal —
 * this matches the original UX and avoids the overhead of a dedicated form.
 */
export function UsersPage() {
  const { showToast } = useToast()
  const { t } = useI18n()
  const { hasPermission } = useAuth()

  const { data: users, loading, reload } = useResource<User>('/api/users')
  const [roles, setRoles] = useState<Role[]>([])
  const [showCreate, setShowCreate] = useState(false)
  const [editingEmail, setEditingEmail] = useState<string | null>(null)
  const [editRoleId, setEditRoleId] = useState<string>('')
  const [deleting, setDeleting] = useState<User | null>(null)

  const canCreate = hasPermission('users', 'create')
  const canUpdate = hasPermission('users', 'update')
  const canDelete = hasPermission('users', 'delete')

  // Load roles once so the inline role-edit dropdown has options.
  // Errors are swallowed silently because the user may lack roles:read
  // (they can still see the current role name badge on each user).
  useEffect(() => {
    apiClient.get<ApiResponse<Role[]>>('/api/roles').then(res => setRoles(res.data)).catch(() => {})
  }, [])

  const handleDelete = async () => {
    if (!deleting) return
    try {
      await apiClient.delete(`/api/users/${encodeURIComponent(deleting.email)}`)
      showToast(t.userDeleted, 'success')
      setDeleting(null)
      reload()
    } catch (err) {
      if (err instanceof ApiClientError) {
        showToast(t[getErrorKey(err.code) as keyof typeof t] || err.message, 'error')
      }
    }
  }

  const startEdit = (user: User) => {
    setEditingEmail(user.email)
    setEditRoleId(String(user.role_id))
  }

  const handleSaveRole = async (email: string) => {
    try {
      await apiClient.put<ApiResponse<User>>(`/api/users/${encodeURIComponent(email)}`, { role_id: Number(editRoleId) })
      showToast(t.userUpdated, 'success')
      setEditingEmail(null)
      reload()
    } catch (err) {
      if (err instanceof ApiClientError) {
        showToast(t[getErrorKey(err.code) as keyof typeof t] || err.message, 'error')
      }
    }
  }

  const roleOptions = roles.map(r => ({ value: String(r.id), label: r.name }))

  const columns: Column<User>[] = [
    { key: 'email', header: t.email, render: u => <span style={{ fontWeight: 500 }}>{u.email}</span> },
    { key: 'name', header: t.name, render: u => u.name },
    {
      key: 'role',
      header: t.role,
      render: u =>
        editingEmail === u.email ? (
          <InlineSelect options={roleOptions} value={editRoleId} onChange={e => setEditRoleId(e.target.value)} />
        ) : (
          <Badge variant={u.role?.name ?? 'viewer'}>{u.role?.name ?? '—'}</Badge>
        ),
    },
  ]

  if (canUpdate || canDelete) {
    columns.push({
      key: 'actions',
      header: t.action,
      render: u => (
        <div style={{ display: 'flex', gap: 6 }}>
          {canUpdate && (
            editingEmail === u.email ? (
              <>
                <Button onClick={() => handleSaveRole(u.email)}>{t.save}</Button>
                <Button variant="outline" onClick={() => setEditingEmail(null)}>{t.cancel}</Button>
              </>
            ) : (
              <Button variant="outline" onClick={() => startEdit(u)}>{t.editRole}</Button>
            )
          )}
          {canDelete && editingEmail !== u.email && (
            <Button variant="danger" onClick={() => setDeleting(u)}>{t.delete}</Button>
          )}
        </div>
      ),
    })
  }

  return (
    <DashboardLayout title={t.usersTitle}>
      <PageHeader
        subtitle={t.usersSubtitle}
        action={canCreate ? <Button onClick={() => setShowCreate(true)}>{t.createUser}</Button> : undefined}
      />

      <Modal open={showCreate} onClose={() => setShowCreate(false)} title={t.newUser} size="sm">
        <UserForm onSuccess={() => { setShowCreate(false); reload() }} />
      </Modal>

      <ConfirmDialog
        open={deleting != null}
        title={t.confirmDeleteTitle}
        message={deleting ? `${t.confirmDeleteMessage} (${deleting.email})` : ''}
        confirmLabel={t.delete}
        cancelLabel={t.cancel}
        danger
        onConfirm={handleDelete}
        onCancel={() => setDeleting(null)}
      />

      <DataTable
        columns={columns}
        rows={users}
        rowKey={u => u.id}
        loading={loading}
        emptyMessage="—"
      />
    </DashboardLayout>
  )
}
