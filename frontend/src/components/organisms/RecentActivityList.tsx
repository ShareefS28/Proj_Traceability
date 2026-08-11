import { useI18n } from '../../i18n'

export interface ActivityEvent {
  id: number
  farm_id: number
  event_type: string
  description: string
  actor_email: string
  created_at: string
}

interface RecentActivityListProps {
  title: string
  events: ActivityEvent[]
  limit?: number
}

export function RecentActivityList({ title, events, limit = 10 }: RecentActivityListProps) {
  const { t } = useI18n()
  const items = (events ?? []).slice(0, limit)

  return (
    <div style={{ background: '#fff', borderRadius: 8, boxShadow: '0 1px 3px rgba(0,0,0,0.1)', padding: 20 }}>
      <h3 style={{ margin: '0 0 16px', fontSize: 16, fontWeight: 600 }}>{title}</h3>
      {items.length === 0 ? (
        <p style={{ color: '#6B7280', textAlign: 'center', padding: '20px 0' }}>{t.noRecentActivity}</p>
      ) : (
        <ul style={{ listStyle: 'none', padding: 0, margin: 0 }}>
          {items.map((event) => (
            <li
              key={event.id}
              style={{ padding: '10px 0', borderBottom: '1px solid #F3F4F6', display: 'flex', gap: 12, alignItems: 'center' }}
            >
              <span
                style={{
                  fontSize: 12,
                  fontWeight: 600,
                  color: '#1B5E20',
                  background: '#E8F5E9',
                  padding: '4px 8px',
                  borderRadius: 4,
                  whiteSpace: 'nowrap',
                }}
              >
                {event.event_type}
              </span>
              <span style={{ flex: 1, color: '#111827' }}>{event.description}</span>
              <span style={{ color: '#6B7280', fontSize: 13 }}>{event.actor_email}</span>
              <span style={{ color: '#9CA3AF', fontSize: 12 }}>{new Date(event.created_at).toLocaleString()}</span>
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}
