import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { Farm } from '../types/master.types'
import { useI18n } from '../i18n'
import { useAuth } from '../auth/AuthContext'
import { usePaginatedResource } from '../lib/usePaginatedResource'
import { useToast } from '../lib/useToast'
import { apiClient, ApiClientError } from '../lib/api'
import { DashboardLayout } from '../components/templates'
import { FarmForm } from '../components/organisms'
import { Button, Badge, Modal, ConfirmDialog } from '../components/atoms'
import { DataTable, PageHeader, RowActions, Column } from '../components/molecules'

export function FarmsPage() {
  const { t, lang } = useI18n()
  const navigate = useNavigate()
  const { hasPermission } = useAuth()
  const { showToast } = useToast()
  const { data: farms, loading, reload, meta, page, perPage, setPage, setPerPage } = usePaginatedResource<Farm>('/api/farms')

  const [editing, setEditing] = useState<Farm | null>(null)
  const [showCreate, setShowCreate] = useState(false)
  const [deleting, setDeleting] = useState<Farm | null>(null)

  const canCreate = hasPermission('farm_lifecycle', 'create')
  const canUpdate = hasPermission('farm_lifecycle', 'update')
  const canDelete = hasPermission('farm_lifecycle', 'delete')

  const handleDelete = async () => {
    if (!deleting) return
    try {
      await apiClient.delete(`/api/farms/${deleting.id}`)
      showToast(t.farmDeleted, 'success')
      setDeleting(null)
      reload()
    } catch (err) {
      if (err instanceof ApiClientError) showToast(err.message, 'error')
    }
  }

  const columns: Column<Farm>[] = [
    { key: 'gid', header: t.gid, render: f => <span style={{ fontFamily: 'monospace', fontWeight: 500 }}>{f.gid}</span> },
    { key: 'farmer', header: t.name, render: f => f.farmer ? `${f.farmer.first_name} ${f.farmer.last_name}` : '-' },
    { key: 'area', header: t.areaRai, render: f => f.area_rai },
    { key: 'province', header: t.province, render: f => {
      const p = f.subdistrict?.district?.province
      if (!p) return '—'
      return lang === 'th' ? p.name_th : p.name_en
    } },
    { key: 'postal', header: t.postalCode, render: f => f.subdistrict?.postal_code ?? '—' },
    { key: 'status', header: t.status, render: f => <Badge variant={f.status}>{f.status}</Badge> },
    { key: 'risk', header: t.riskLevel, render: f => f.risk_level || '-' },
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
    <DashboardLayout title={t.farmsTitle}>
      <PageHeader
        subtitle={t.farmsSubtitle}
        action={canCreate ? <Button onClick={() => setShowCreate(true)}>{t.addFarm}</Button> : undefined}
      />

      <Modal open={showCreate} onClose={() => setShowCreate(false)} title={t.newFarm} size="xl">
        <FarmForm onSuccess={() => { setShowCreate(false); reload() }} />
      </Modal>

      <Modal open={editing != null} onClose={() => setEditing(null)} title={t.editFarm} size="xl">
        {editing && <FarmForm initial={editing} onSuccess={() => { setEditing(null); reload() }} />}
      </Modal>

      <ConfirmDialog
        open={deleting != null}
        title={t.confirmDeleteTitle}
        message={deleting ? `${t.confirmDeleteMessage} (${deleting.gid})` : ''}
        confirmLabel={t.delete}
        cancelLabel={t.cancel}
        danger
        onConfirm={handleDelete}
        onCancel={() => setDeleting(null)}
      />

      <DataTable
        columns={columns}
        rows={farms}
        rowKey={f => f.id}
        loading={loading}
        emptyMessage={t.noFarms}
        onRowClick={f => navigate(`/farms/${f.id}`)}
        pagination={{ meta, page, perPage, onPageChange: setPage, onPerPageChange: setPerPage }}
      />
    </DashboardLayout>
  )
}
