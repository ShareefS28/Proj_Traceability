import { ReactNode } from 'react'
import { Card, Badge, Button } from '../atoms'
import { useI18n } from '../../i18n'
import { Farm } from '../../types/master.types'

interface FarmHeaderCardProps {
  farm: Farm
  onEdit?: () => void
  onDelete?: () => void
}

/**
 * FarmHeaderCard renders the top info card of the Farm detail page —
 * a grid of key/value tiles for GID, farmer, area, status, coordinates,
 * and optional Edit/Delete action buttons in the top-right.
 */
export function FarmHeaderCard({ farm, onEdit, onDelete }: FarmHeaderCardProps) {
  const { t, lang } = useI18n()

  const tile = (label: string, value: ReactNode, monospace = false): ReactNode => (
    <div>
      <div style={{ fontSize: 12, color: '#6C757D' }}>{label}</div>
      <div style={monospace ? { fontFamily: 'monospace', fontWeight: 600 } : undefined}>{value}</div>
    </div>
  )

  const province = farm.subdistrict?.district?.province
  const district = farm.subdistrict?.district
  const subdistrict = farm.subdistrict
  const localized = (name_en?: string, name_th?: string) => {
    if (!name_en && !name_th) return '-'
    return lang === 'th' ? (name_th || name_en) : (name_en || name_th)
  }

  return (
    <Card style={{ padding: 20, marginBottom: 20 }}>
      {(onEdit || onDelete) && (
        <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 8, marginBottom: 12 }}>
          {onEdit && <Button variant="outline" onClick={onEdit}>{t.editFarm}</Button>}
          {onDelete && <Button variant="danger" onClick={onDelete}>{t.delete}</Button>}
        </div>
      )}
      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(140px, 1fr))', gap: 16 }}>
        {tile(t.gid, farm.gid, true)}
        {tile(t.name, farm.farmer ? `${farm.farmer.first_name} ${farm.farmer.last_name}` : '-')}
        {tile(t.areaRai, farm.area_rai)}
        {tile(t.status, <Badge variant={farm.status}>{farm.status}</Badge>)}
        {tile(t.riskLevel, farm.risk_level || '-')}
        {tile(t.province, localized(province?.name_en, province?.name_th))}
        {tile(t.district, localized(district?.name_en, district?.name_th))}
        {tile(t.subdistrict, localized(subdistrict?.name_en, subdistrict?.name_th))}
        {tile(t.postalCode, subdistrict?.postal_code || '-')}
        {tile(t.latitude, farm.latitude != null ? farm.latitude.toFixed(6) : '-', true)}
        {tile(t.longitude, farm.longitude != null ? farm.longitude.toFixed(6) : '-', true)}
      </div>
    </Card>
  )
}
