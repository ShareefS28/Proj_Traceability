import { Button } from '../atoms'
import { useI18n } from '../../i18n'

interface RowActionsProps {
  onEdit?: () => void
  onDelete?: () => void
  editLabel?: string
  deleteLabel?: string
}

/**
 * RowActions renders a compact button group for edit/delete actions inside a
 * DataTable row. Buttons call `e.stopPropagation()` so clicking them doesn't
 * trigger row-click handlers (e.g. navigate-to-detail).
 */
export function RowActions({ onEdit, onDelete, editLabel, deleteLabel }: RowActionsProps) {
  const { t } = useI18n()
  const stop = (fn?: () => void) => (e: React.MouseEvent) => {
    e.stopPropagation()
    fn?.()
  }
  return (
    <div style={{ display: 'flex', gap: 6 }}>
      {onEdit && (
        <Button variant="outline" onClick={stop(onEdit)}>{editLabel ?? t.editRole}</Button>
      )}
      {onDelete && (
        <Button variant="danger" onClick={stop(onDelete)}>{deleteLabel ?? t.delete}</Button>
      )}
    </div>
  )
}
