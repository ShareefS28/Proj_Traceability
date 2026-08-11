import { Button } from '../atoms'
import { useI18n } from '../../i18n'
import { PageMeta } from '../../types/master.types'

interface PaginationProps {
  meta: PageMeta
  page: number
  perPage: number
  onPageChange: (page: number) => void
  onPerPageChange: (perPage: number) => void
  perPageOptions?: number[]
}

export function Pagination({ meta, page, perPage, onPageChange, onPerPageChange, perPageOptions = [10, 20, 50, 100] }: PaginationProps) {
  const { t } = useI18n()
  const canPrev = page > 1
  const canNext = page < meta.total_pages

  return (
    <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', padding: '12px 16px', borderTop: '1px solid #E9ECEF', gap: 12, flexWrap: 'wrap' }}>
      <div style={{ fontSize: 13, color: '#6C757D' }}>
        {t.paginationShowing} {meta.total === 0 ? 0 : (page - 1) * perPage + 1}–{Math.min(page * perPage, meta.total)} {t.paginationOf} {meta.total}
      </div>
      <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
        <label style={{ fontSize: 13, color: '#6C757D' }}>{t.paginationRowsPerPage}:</label>
        <select className="form-input" style={{ padding: '4px 8px', fontSize: 13, width: 'auto' }} value={perPage} onChange={e => { onPerPageChange(Number(e.target.value)); onPageChange(1) }}>
          {perPageOptions.map(n => <option key={n} value={n}>{n}</option>)}
        </select>
        <Button variant="outline" disabled={!canPrev} onClick={() => onPageChange(page - 1)}>{t.paginationPrev}</Button>
        <span style={{ fontSize: 13, minWidth: 80, textAlign: 'center' }}>
          {t.paginationPage} {page} {t.paginationOf} {Math.max(meta.total_pages, 1)}
        </span>
        <Button variant="outline" disabled={!canNext} onClick={() => onPageChange(page + 1)}>{t.paginationNext}</Button>
      </div>
    </div>
  )
}
