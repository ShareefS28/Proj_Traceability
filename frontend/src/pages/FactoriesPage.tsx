import { useState } from 'react'
import { Factory } from '../types/master.types'
import { useI18n } from '../i18n'
import { useAuth } from '../auth/AuthContext'
import { usePaginatedResource } from '../lib/usePaginatedResource'
import { useToast } from '../lib/useToast'
import { apiClient, ApiClientError } from '../lib/api'
import { DashboardLayout } from '../components/templates'
import { FactoryForm } from '../components/organisms'
import { Button, Modal, ConfirmDialog } from '../components/atoms'
import { DataTable, PageHeader, RowActions, Column } from '../components/molecules'

export function FactoriesPage() {
  const { t, lang } = useI18n()
  const { hasPermission } = useAuth()
  const { showToast } = useToast()
  const { data: factories, loading, reload, meta, page, perPage, setPage, setPerPage } = usePaginatedResource<Factory>('/api/factories')

  const [editing, setEditing] = useState<Factory | null>(null)
  const [showCreate, setShowCreate] = useState(false)
  const [deleting, setDeleting] = useState<Factory | null>(null)

  const canCreate = hasPermission('settings', 'create')
  const canUpdate = hasPermission('settings', 'update')
  const canDelete = hasPermission('settings', 'delete')

  const handleDelete = async () => {
    if (!deleting) return
    try {
      await apiClient.delete(`/api/factories/${deleting.id}`)
      showToast(t.factoryDeleted, 'success')
      setDeleting(null)
      reload()
    } catch (err) {
      if (err instanceof ApiClientError) showToast(err.message, 'error')
    }
  }

  const columns: Column<Factory>[] = [
    { key: 'code', header: t.code, render: f => <span style={{ fontFamily: 'monospace', fontWeight: 500 }}>{f.code}</span> },
    { key: 'name', header: t.name, render: f => f.name },
    { key: 'province', header: t.province, render: f => {
      const p = f.subdistrict?.district?.province
      if (!p) return '—'
      return lang === 'th' ? p.name_th : p.name_en
    } },
  ]

  if (canUpdate || canDelete) {
    columns.push({
      key: 'actions',
      header: t.action,
      render: f => (
        <RowActions
          onEdit={canUpdate ? () => setEditing(f) : undefined}
          onDelete={canDelete ? () => setDeleting(f) : undefined}
        />
      ),
    })
  }

  return (
    <DashboardLayout title={t.factoriesTitle}>
      <PageHeader
        subtitle={t.factoriesSubtitle}
        action={canCreate ? <Button onClick={() => setShowCreate(true)}>{t.addFactory}</Button> : undefined}
      />

      <Modal open={showCreate} onClose={() => setShowCreate(false)} title={t.newFactory} size="lg">
        <FactoryForm onSuccess={() => { setShowCreate(false); reload() }} />
      </Modal>

      <Modal open={editing != null} onClose={() => setEditing(null)} title={t.editFactory} size="lg">
        {editing && <FactoryForm initial={editing} onSuccess={() => { setEditing(null); reload() }} />}
      </Modal>

      <ConfirmDialog
        open={deleting != null}
        title={t.confirmDeleteTitle}
        message={deleting ? `${t.confirmDeleteMessage} (${deleting.code} — ${deleting.name})` : ''}
        confirmLabel={t.delete}
        cancelLabel={t.cancel}
        danger
        onConfirm={handleDelete}
        onCancel={() => setDeleting(null)}
      />

      <DataTable
        columns={columns}
        rows={factories}
        rowKey={f => f.id}
        loading={loading}
        emptyMessage={t.noFactories}
        pagination={{ meta, page, perPage, onPageChange: setPage, onPerPageChange: setPerPage }}
      />
    </DashboardLayout>
  )
}
