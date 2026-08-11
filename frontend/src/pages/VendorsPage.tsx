import { useState } from 'react'
import { Vendor } from '../types/master.types'
import { useI18n } from '../i18n'
import { useAuth } from '../auth/AuthContext'
import { usePaginatedResource } from '../lib/usePaginatedResource'
import { useToast } from '../lib/useToast'
import { apiClient, ApiClientError } from '../lib/api'
import { DashboardLayout } from '../components/templates'
import { VendorForm } from '../components/organisms'
import { Button, Modal, ConfirmDialog } from '../components/atoms'
import { DataTable, PageHeader, RowActions, Column } from '../components/molecules'

export function VendorsPage() {
  const { t, lang } = useI18n()
  const { hasPermission } = useAuth()
  const { showToast } = useToast()
  const { data: vendors, loading, reload, meta, page, perPage, setPage, setPerPage } = usePaginatedResource<Vendor>('/api/vendors')

  const [editing, setEditing] = useState<Vendor | null>(null)
  const [showCreate, setShowCreate] = useState(false)
  const [deleting, setDeleting] = useState<Vendor | null>(null)

  const canCreate = hasPermission('traceability', 'create')
  const canUpdate = hasPermission('traceability', 'update')
  const canDelete = hasPermission('traceability', 'delete')

  const handleDelete = async () => {
    if (!deleting) return
    try {
      await apiClient.delete(`/api/vendors/${deleting.id}`)
      showToast(t.vendorDeleted, 'success')
      setDeleting(null)
      reload()
    } catch (err) {
      if (err instanceof ApiClientError) showToast(err.message, 'error')
    }
  }

  const columns: Column<Vendor>[] = [
    { key: 'code', header: t.vendorCode, render: v => <span style={{ fontFamily: 'monospace', fontWeight: 500 }}>{v.vendor_code}</span> },
    { key: 'name', header: t.name, render: v => v.name },
    { key: 'type', header: t.type, render: v => v.type || '-' },
    { key: 'province', header: t.province, render: v => {
      const p = v.subdistrict?.district?.province
      if (!p) return '—'
      return lang === 'th' ? p.name_th : p.name_en
    } },
    { key: 'factory', header: t.factory, render: v => v.factory?.name || '-' },
  ]

  if (canUpdate || canDelete) {
    columns.push({
      key: 'actions',
      header: t.action,
      render: v => (
        <RowActions
          onEdit={canUpdate ? () => setEditing(v) : undefined}
          onDelete={canDelete ? () => setDeleting(v) : undefined}
        />
      ),
    })
  }

  return (
    <DashboardLayout title={t.vendorsTitle}>
      <PageHeader
        subtitle={t.vendorsSubtitle}
        action={canCreate ? <Button onClick={() => setShowCreate(true)}>{t.addVendor}</Button> : undefined}
      />

      <Modal open={showCreate} onClose={() => setShowCreate(false)} title={t.newVendor} size="lg">
        <VendorForm onSuccess={() => { setShowCreate(false); reload() }} />
      </Modal>

      <Modal open={editing != null} onClose={() => setEditing(null)} title={t.editVendor} size="lg">
        {editing && <VendorForm initial={editing} onSuccess={() => { setEditing(null); reload() }} />}
      </Modal>

      <ConfirmDialog
        open={deleting != null}
        title={t.confirmDeleteTitle}
        message={deleting ? `${t.confirmDeleteMessage} (${deleting.vendor_code} — ${deleting.name})` : ''}
        confirmLabel={t.delete}
        cancelLabel={t.cancel}
        danger
        onConfirm={handleDelete}
        onCancel={() => setDeleting(null)}
      />

      <DataTable
        columns={columns}
        rows={vendors}
        rowKey={v => v.id}
        loading={loading}
        emptyMessage={t.noVendors}
        pagination={{ meta, page, perPage, onPageChange: setPage, onPerPageChange: setPerPage }}
      />
    </DashboardLayout>
  )
}
