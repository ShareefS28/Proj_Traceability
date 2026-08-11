import { useState, useEffect } from 'react'
import { useI18n } from '../i18n'
import { useAuth } from '../auth/AuthContext'
import { useResource } from '../lib/useResource'
import { DashboardLayout } from '../components/templates'
import { RoleForm, PermissionEditor } from '../components/organisms'
import { Button, Modal, ConfirmDialog } from '../components/atoms'
import { DataTable, PageHeader, Column } from '../components/molecules'
import { useToast } from '../lib/useToast'
import { apiClient, ApiClientError, getErrorKey } from '../lib/api'
import { Role, Permission, ApiResponse } from '../types/auth.types'

/**
 * RolesPage lists roles and lets admins create/delete them and edit their
 * permission sets. Two-column layout: role list on the left, permission
 * editor on the right (shown only when a role is selected).
 */
export function RolesPage() {
  const { t } = useI18n()
  const { showToast } = useToast()
  const { hasPermission } = useAuth()

  const { data: roles, loading, reload } = useResource<Role>('/api/roles')
  const [permissions, setPermissions] = useState<Permission[]>([])
  const [selectedRole, setSelectedRole] = useState<Role | null>(null)
  const [showCreate, setShowCreate] = useState(false)
  const [deleting, setDeleting] = useState<Role | null>(null)

  const canCreate = hasPermission('roles', 'create')
  const canUpdate = hasPermission('roles', 'update')
  const canDelete = hasPermission('roles', 'delete')

  useEffect(() => {
    apiClient.get<ApiResponse<Permission[]>>('/api/roles/permissions')
      .then(res => setPermissions(res.data))
      .catch(() => { /* may not have roles:read — leave empty */ })
  }, [])

  const handleDelete = async () => {
    if (!deleting) return
    try {
      await apiClient.delete(`/api/roles/${deleting.id}`)
      showToast(t.roleDeleted, 'success')
      if (selectedRole?.id === deleting.id) setSelectedRole(null)
      setDeleting(null)
      reload()
    } catch (err) {
      if (err instanceof ApiClientError) {
        showToast(t[getErrorKey(err.code) as keyof typeof t] || err.message, 'error')
      }
    }
  }

  const columns: Column<Role>[] = [
    { key: 'name', header: t.roleName, render: r => <span style={{ fontWeight: 500 }}>{r.name}</span> },
  ]

  if (canDelete) {
    columns.push({
      key: 'actions',
      header: t.action,
      render: r => (
        <Button variant="danger" onClick={e => { e.stopPropagation(); setDeleting(r) }}>{t.delete}</Button>
      ),
    })
  }

  return (
    <DashboardLayout title={t.rolesTitle}>
      <PageHeader
        subtitle={t.rolesSubtitle}
        action={canCreate ? <Button onClick={() => setShowCreate(true)}>{t.createRole}</Button> : undefined}
      />

      <Modal open={showCreate} onClose={() => setShowCreate(false)} title={t.createRole} size="sm">
        <RoleForm onSuccess={() => { setShowCreate(false); reload() }} />
      </Modal>

      <ConfirmDialog
        open={deleting != null}
        title={t.confirmDeleteTitle}
        message={deleting ? `${t.confirmDeleteMessage} (${deleting.name})` : ''}
        confirmLabel={t.delete}
        cancelLabel={t.cancel}
        danger
        onConfirm={handleDelete}
        onCancel={() => setDeleting(null)}
      />

      <div style={{ display: 'grid', gridTemplateColumns: '1fr 2fr', gap: 20 }}>
        <DataTable
          columns={columns}
          rows={roles}
          rowKey={r => r.id}
          loading={loading}
          emptyMessage="—"
          onRowClick={r => setSelectedRole(r)}
        />

        {selectedRole && canUpdate && (
          <PermissionEditor role={selectedRole} allPermissions={permissions} onSaved={reload} />
        )}
      </div>
    </DashboardLayout>
  )
}
