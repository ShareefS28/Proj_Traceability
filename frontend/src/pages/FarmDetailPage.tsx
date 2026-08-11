import { useState } from 'react'
import { useParams, useNavigate } from 'react-router-dom'
import { apiClient, ApiClientError } from '../lib/api'
import { useFarmDetail } from '../lib/useFarmDetail'
import { FarmEvent, FarmSnapshot, ApprovalRequest } from '../types/master.types'
import { useI18n } from '../i18n'
import { useAuth } from '../auth/AuthContext'
import { useToast } from '../lib/useToast'
import { DashboardLayout } from '../components/templates'
import { Badge, Modal, ConfirmDialog } from '../components/atoms'
import {
  FarmForm,
  FarmHeaderCard,
  FarmStatusTransitions,
  FarmBoundaryEditor,
  AddFarmEventForm,
} from '../components/organisms'
import { DataTable, Tabs, Column, TabDefinition } from '../components/molecules'

type TabKey = 'events' | 'history' | 'approvals'

/**
 * FarmDetailPage — thin composition of atomic pieces.
 * Data lifecycle is owned by useFarmDetail; each section (header, transitions,
 * boundary editor, tabs) is its own organism/molecule.
 */
export function FarmDetailPage() {
  const { id } = useParams<{ id: string }>()
  const navigate = useNavigate()
  const { t } = useI18n()
  const { hasPermission } = useAuth()
  const { showToast } = useToast()

  const canUpdate = hasPermission('farm_lifecycle', 'update')
  const canDelete = hasPermission('farm_lifecycle', 'delete')

  const { farm, events, snapshots, approvals, loading, reload, reloadFarm } = useFarmDetail(id)

  const [tab, setTab] = useState<TabKey>('events')
  const [showEventModal, setShowEventModal] = useState(false)
  const [showEditFarm, setShowEditFarm] = useState(false)
  const [confirmDelete, setConfirmDelete] = useState(false)

  const handleDeleteFarm = async () => {
    if (!id) return
    try {
      await apiClient.delete(`/api/farms/${id}`)
      showToast(t.farmDeleted, 'success')
      navigate('/farms')
    } catch (err) {
      if (err instanceof ApiClientError) showToast(err.message, 'error')
    }
  }

  // Column definitions per tab
  const eventColumns: Column<FarmEvent>[] = [
    { key: 'type', header: t.eventType, render: ev => ev.event_type },
    { key: 'desc', header: t.description, render: ev => ev.description },
    { key: 'actor', header: t.action, render: ev => ev.actor_email },
    { key: 'at', header: 'Created At', render: ev => new Date(ev.created_at).toLocaleString() },
  ]

  const snapshotColumns: Column<FarmSnapshot>[] = [
    { key: 'v', header: t.version, render: s => s.version },
    { key: 'status', header: t.status, render: s => <Badge variant={s.status}>{s.status}</Badge> },
    { key: 'by', header: t.requestedBy, render: s => s.created_by },
    { key: 'at', header: 'Created At', render: s => new Date(s.created_at).toLocaleString() },
  ]

  const approvalColumns: Column<ApprovalRequest>[] = [
    { key: 'status', header: t.status, render: ap => <Badge variant={ap.status}>{ap.status}</Badge> },
    { key: 'change', header: t.changeStatus, render: ap => `${ap.old_value} → ${ap.new_value}` },
    { key: 'req', header: t.requestedBy, render: ap => ap.requested_by },
    { key: 'rev', header: t.reviewedBy, render: ap => ap.reviewed_by || '-' },
    { key: 'note', header: t.note, render: ap => ap.review_note || '-' },
  ]

  const tabDefs: TabDefinition[] = [
    { key: 'events', label: t.eventTimeline },
    { key: 'history', label: t.history },
    { key: 'approvals', label: t.approvals },
  ]

  const sortedEvents = [...events].sort((a, b) => b.id - a.id)
  const sortedSnapshots = [...snapshots].sort((a, b) => b.version - a.version)

  if (loading) {
    return (
      <DashboardLayout title={t.farmDetailTitle}>
        <div style={{ padding: 40, textAlign: 'center', color: '#6C757D' }}>{t.loading}</div>
      </DashboardLayout>
    )
  }

  if (!farm) {
    return (
      <DashboardLayout title={t.farmDetailTitle}>
        <div style={{ padding: 40, textAlign: 'center', color: '#EF4444' }}>{t.failedToLoad}</div>
      </DashboardLayout>
    )
  }

  return (
    <DashboardLayout title={farm.gid}>
      <FarmHeaderCard
        farm={farm}
        onEdit={canUpdate ? () => setShowEditFarm(true) : undefined}
        onDelete={canDelete ? () => setConfirmDelete(true) : undefined}
      />

      <FarmStatusTransitions
        farmID={farm.id}
        currentStatus={farm.status}
        canUpdate={canUpdate}
        onAddEvent={() => setShowEventModal(true)}
        onChanged={reload}
      />

      <FarmBoundaryEditor farm={farm} canUpdate={canUpdate} onSaved={reloadFarm} />

      <Tabs tabs={tabDefs} active={tab} onChange={k => setTab(k as TabKey)}>
        {tab === 'events' && (
          <DataTable columns={eventColumns} rows={sortedEvents} rowKey={ev => ev.id} emptyMessage="—" />
        )}
        {tab === 'history' && (
          <DataTable columns={snapshotColumns} rows={sortedSnapshots} rowKey={s => s.id} emptyMessage="—" />
        )}
        {tab === 'approvals' && (
          <DataTable columns={approvalColumns} rows={approvals} rowKey={ap => ap.id} emptyMessage="—" />
        )}
      </Tabs>

      {/* Add event modal */}
      <Modal open={showEventModal} onClose={() => setShowEventModal(false)} title={t.newEvent}>
        <AddFarmEventForm
          farmID={farm.id}
          onSuccess={() => { setShowEventModal(false); reload() }}
        />
      </Modal>

      {/* Edit farm modal */}
      <Modal open={showEditFarm} onClose={() => setShowEditFarm(false)} title={t.editFarm} size="xl">
        <FarmForm initial={farm} onSuccess={() => { setShowEditFarm(false); reload() }} />
      </Modal>

      {/* Confirm delete farm */}
      <ConfirmDialog
        open={confirmDelete}
        title={t.confirmDeleteTitle}
        message={`${t.confirmDeleteMessage} (${farm.gid})`}
        confirmLabel={t.delete}
        cancelLabel={t.cancel}
        danger
        onConfirm={handleDeleteFarm}
        onCancel={() => setConfirmDelete(false)}
      />
    </DashboardLayout>
  )
}
