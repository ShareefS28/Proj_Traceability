import { MapContainer, TileLayer, CircleMarker, Popup } from 'react-leaflet'
import 'leaflet/dist/leaflet.css'
import { useI18n } from '../../i18n'

export interface FarmMapPoint {
  id: number
  gid: string
  latitude: number
  longitude: number
  status: string
  risk_level: string
}

interface FarmMapProps {
  title: string
  farms: FarmMapPoint[]
  center?: [number, number]
  zoom?: number
  height?: number
}

const STATUS_COLORS: Record<string, string> = {
  draft: '#9CA3AF',
  pending_verification: '#F59E0B',
  approved: '#3B82F6',
  active: '#10B981',
  young_rubber: '#10B981',
  mature_rubber: '#10B981',
  non_rubber: '#92400E',
  suspended: '#EF4444',
  archived: '#6B7280',
}

export function FarmMap({ title, farms, center = [13.7, 100.5], zoom = 6, height = 400 }: FarmMapProps) {
  const { t } = useI18n()

  return (
    <div style={{ background: '#fff', borderRadius: 8, boxShadow: '0 1px 3px rgba(0,0,0,0.1)', padding: 20 }}>
      <h3 style={{ margin: '0 0 12px', fontSize: 16, fontWeight: 600 }}>{title}</h3>
      <MapContainer center={center} zoom={zoom} style={{ height, width: '100%', borderRadius: 6 }}>
        <TileLayer
          attribution='&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a>'
          url="https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png"
        />
        {(farms ?? []).map((farm) => (
          <CircleMarker
            key={farm.id}
            center={[farm.latitude, farm.longitude]}
            radius={8}
            pathOptions={{
              color: STATUS_COLORS[farm.status] || '#9CA3AF',
              fillColor: STATUS_COLORS[farm.status] || '#9CA3AF',
              fillOpacity: 0.7,
            }}
          >
            <Popup>
              <div>
                <strong>{farm.gid}</strong>
                <br />
                {t.popupStatus}: {farm.status}
                <br />
                {t.popupRisk}: {farm.risk_level || '-'}
              </div>
            </Popup>
          </CircleMarker>
        ))}
      </MapContainer>
    </div>
  )
}
