import { useState } from 'react'
import { Farmer } from '../types/master.types'
import { useI18n } from '../i18n'
import { useAuth } from '../auth/AuthContext'
import { usePaginatedResource } from '../lib/usePaginatedResource'
import { useToast } from '../lib/useToast'
import { apiClient, ApiClientError } from '../lib/api'
import { DashboardLayout } from '../components/templates'
import { FarmerForm } from '../components/organisms'
import { Button, Modal, ConfirmDialog } from '../components/atoms'
import { DataTable, PageHeader, RowActions, Column } from '../components/molecules'

export function FarmersPage() {
  const { t, lang } = useI18n()
  const { hasPermission } = useAuth()
  const { showToast } = useToast()
  const { data: farmers, loading, reload, meta, page, perPage, setPage, setPerPage } = usePaginatedResource<Farmer>('/api/farmers')

  const [editing, setEditing] = useState<Farmer | null>(null)
  const [showCreate, setShowCreate] = useState(false)
  const [deleting, setDeleting] = useState<Farmer | null>(null)

  const canCreate = hasPermission('farm_lifecycle', 'create')
  const canUpdate = hasPermission('farm_lifecycle', 'update')
  const canDelete = hasPermission('farm_lifecycle', 'delete')

  const handleDelete = async () => {
    if (!deleting) return
    try {
      await apiClient.delete(`/api/farmers/${deleting.id}`)
      showToast(t.farmerDeleted, 'success')
      setDeleting(null)
      reload()
    } catch (err) {
      if (err instanceof ApiClientError) showToast(err.message, 'error')
    }
  }

  const columns: Column<Farmer>[] = [
    { key: 'farmer_code', header: t.farmerCode, render: f => <span style={{ fontFamily: 'monospace', fontWeight: 500 }}>{f.farmer_code}</span> },
    { key: 'citizen_id', header: t.citizenId, render: f => f.citizen_id },
    { key: 'name', header: t.name, render: f => `${f.first_name} ${f.last_name}` },
    { key: 'phone', header: t.phone, render: f => f.phone || '-' },
    { key: 'province', header: t.province, render: f => {
      const p = f.subdistrict?.district?.province
      if (!p) return '—'
      return lang === 'th' ? p.name_th : p.name_en
    } },
    { key: 'district', header: t.district, render: f => {
      const d = f.subdistrict?.district
      if (!d) return '—'
      return lang === 'th' ? d.name_th : d.name_en
    } },
    { key: 'postal', header: t.postalCode, render: f => f.subdistrict?.postal_code ?? '—' },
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
    <DashboardLayout title={t.farmersTitle}>
      <PageHeader
        subtitle={t.farmersSubtitle}
        action={canCreate ? <Button onClick={() => setShowCreate(true)}>{t.addFarmer}</Button> : undefined}
      />

      <Modal open={showCreate} onClose={() => setShowCreate(false)} title={t.newFarmer} size="lg">
        <FarmerForm onSuccess={() => { setShowCreate(false); reload() }} />
      </Modal>

      <Modal open={editing != null} onClose={() => setEditing(null)} title={t.editFarmer} size="lg">
        {editing && <FarmerForm initial={editing} onSuccess={() => { setEditing(null); reload() }} />}
      </Modal>

      <ConfirmDialog
        open={deleting != null}
        title={t.confirmDeleteTitle}
        message={deleting ? `${t.confirmDeleteMessage} (${deleting.farmer_code} — ${deleting.first_name} ${deleting.last_name})` : ''}
        confirmLabel={t.delete}
        cancelLabel={t.cancel}
        danger
        onConfirm={handleDelete}
        onCancel={() => setDeleting(null)}
      />

      <DataTable
        columns={columns}
        rows={farmers}
        rowKey={f => f.id}
        loading={loading}
        emptyMessage={t.noFarmers}
        pagination={{ meta, page, perPage, onPageChange: setPage, onPerPageChange: setPerPage }}
      />
    </DashboardLayout>
  )
}
