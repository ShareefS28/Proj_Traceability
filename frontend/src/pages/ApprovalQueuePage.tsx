import { useState } from 'react'
import { apiClient, ApiClientError } from '../lib/api'
import { usePaginatedResource } from '../lib/usePaginatedResource'
import { ApprovalRequest } from '../types/master.types'
import { useI18n } from '../i18n'
import { useAuth } from '../auth/AuthContext'
import { useToast } from '../lib/useToast'
import { DashboardLayout } from '../components/templates'
import { Button, Modal } from '../components/atoms'
import { DataTable, PageHeader, Column } from '../components/molecules'

type ReviewAction = 'approve' | 'reject' | 'return'

export function ApprovalQueuePage() {
  const { t } = useI18n()
  const { hasPermission } = useAuth()
  const { showToast } = useToast()
  const { data: approvals, loading, reload, meta, page, perPage, setPage, setPerPage } = usePaginatedResource<ApprovalRequest>('/api/approvals?status=pending')

  const [review, setReview] = useState<{ id: number; action: ReviewAction } | null>(null)
  const [note, setNote] = useState('')

  const canReview = hasPermission('farm_lifecycle', 'approve')

  const openReview = (id: number, action: ReviewAction) => {
    setReview({ id, action })
    setNote('')
  }

  const actionLabel = (action: ReviewAction): string => {
    if (action === 'approve') return t.approve
    if (action === 'reject') return t.reject
    return t.returnForEdit
  }

  const successMsg = (action: ReviewAction): string => {
    if (action === 'approve') return t.reviewApproved
    if (action === 'reject') return t.reviewRejected
    return t.reviewReturned
  }

  const submitReview = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!review) return
    try {
      await apiClient.post<{ data: ApprovalRequest }>(`/api/approvals/${review.id}/review`, {
        action: review.action,
        note,
      })
      showToast(successMsg(review.action), 'success')
      setReview(null)
      setNote('')
      reload()
    } catch (err) {
      if (err instanceof ApiClientError) showToast(err.message, 'error')
    }
  }

  const columns: Column<ApprovalRequest>[] = [
    { key: 'id', header: 'ID', render: ap => ap.id },
    { key: 'entity', header: 'Entity', render: ap => `${ap.entity_type} #${ap.entity_id}` },
    { key: 'type', header: 'Type', render: ap => ap.request_type },
    { key: 'change', header: 'Change', render: ap => `${ap.old_value} → ${ap.new_value}` },
    { key: 'reason', header: t.reason, render: ap => ap.reason || '-' },
    { key: 'requestedBy', header: t.requestedBy, render: ap => ap.requested_by },
    { key: 'createdAt', header: 'Created At', render: ap => new Date(ap.created_at).toLocaleString() },
  ]

  if (canReview) {
    columns.push({
      key: 'actions',
      header: t.action,
      render: ap => (
        <div style={{ display: 'flex', gap: 6 }}>
          <Button variant="primary" onClick={() => openReview(ap.id, 'approve')}>{t.approve}</Button>
          <Button variant="danger" onClick={() => openReview(ap.id, 'reject')}>{t.reject}</Button>
          <Button variant="outline" onClick={() => openReview(ap.id, 'return')}>{t.returnForEdit}</Button>
        </div>
      ),
    })
  }

  return (
    <DashboardLayout title={t.approvalsTitle}>
      <PageHeader subtitle={t.approvalsSubtitle} />
      <DataTable
        columns={columns}
        rows={approvals}
        rowKey={ap => ap.id}
        loading={loading}
        emptyMessage={t.noPendingApprovals}
        pagination={{ meta, page, perPage, onPageChange: setPage, onPerPageChange: setPerPage }}
      />
      <Modal open={review !== null} onClose={() => setReview(null)} title={review ? actionLabel(review.action) : ''}>
        <form onSubmit={submitReview} style={{ display: 'grid', gap: 12 }}>
          <div className="form-group">
            <label htmlFor="review-note">{t.note}</label>
            <textarea
              id="review-note"
              className="form-input"
              rows={3}
              value={note}
              onChange={e => setNote(e.target.value)}
            />
          </div>
          <Button type="submit">{review ? actionLabel(review.action) : ''}</Button>
        </form>
      </Modal>
    </DashboardLayout>
  )
}
