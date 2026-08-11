import { ReactNode } from 'react'
import { Card } from '../atoms'
import { useI18n } from '../../i18n'
import { Pagination } from './Pagination'
import { PageMeta } from '../../types/master.types'

export interface Column<T> {
  key: string
  header: string
  render: (row: T) => ReactNode
  width?: string
}

interface PaginationConfig {
  meta: PageMeta
  page: number
  perPage: number
  onPageChange: (page: number) => void
  onPerPageChange: (perPage: number) => void
}

interface DataTableProps<T> {
  columns: Column<T>[]
  rows: T[]
  rowKey: (row: T) => string | number
  loading?: boolean
  emptyMessage?: string
  onRowClick?: (row: T) => void
  pagination?: PaginationConfig
}

/**
 * DataTable renders a titled Card with a table styled by the project's
 * `.table-container` + `table` global CSS. Shows a loading row, empty-state
 * row, and optional row-click handler.
 */
export function DataTable<T>({ columns, rows, rowKey, loading = false, emptyMessage, onRowClick, pagination }: DataTableProps<T>) {
  const { t } = useI18n()
  const colCount = columns.length

  return (
    <Card>
      <div className="table-container">
        <table>
          <thead>
            <tr>
              {columns.map(col => (
                <th key={col.key} style={col.width ? { width: col.width } : undefined}>{col.header}</th>
              ))}
            </tr>
          </thead>
          <tbody>
            {loading && (
              <tr><td colSpan={colCount} style={{ textAlign: 'center', padding: 32 }}>{t.loading}</td></tr>
            )}
            {!loading && rows.map(row => (
              <tr
                key={rowKey(row)}
                onClick={onRowClick ? () => onRowClick(row) : undefined}
                style={onRowClick ? { cursor: 'pointer' } : undefined}
              >
                {columns.map(col => (
                  <td key={col.key}>{col.render(row)}</td>
                ))}
              </tr>
            ))}
            {!loading && rows.length === 0 && (
              <tr>
                <td colSpan={colCount} style={{ textAlign: 'center', padding: 32, color: '#6C757D' }}>
                  {emptyMessage ?? '—'}
                </td>
              </tr>
            )}
          </tbody>
        </table>
      </div>
      {pagination && (
        <Pagination
          meta={pagination.meta}
          page={pagination.page}
          perPage={pagination.perPage}
          onPageChange={pagination.onPageChange}
          onPerPageChange={pagination.onPerPageChange}
        />
      )}
    </Card>
  )
}
