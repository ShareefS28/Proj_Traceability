interface KpiCardProps {
  title: string
  value: number | string
  color: string
  onClick?: () => void
}

export function KpiCard({ title, value, color, onClick }: KpiCardProps) {
  const style: React.CSSProperties = {
    background: '#fff',
    borderRadius: 8,
    boxShadow: '0 1px 3px rgba(0,0,0,0.1)',
    padding: 20,
    borderLeft: `4px solid ${color}`,
    cursor: onClick ? 'pointer' : 'default',
    transition: 'box-shadow 0.2s',
  }

  return (
    <div
      style={style}
      onClick={onClick}
      role={onClick ? 'button' : undefined}
      tabIndex={onClick ? 0 : undefined}
      onKeyDown={onClick ? (e) => e.key === 'Enter' && onClick() : undefined}
    >
      <p style={{ color: '#6B7280', fontSize: 13, margin: 0, marginBottom: 4 }}>{title}</p>
      <p style={{ fontSize: 28, fontWeight: 700, margin: 0, color: '#111827' }}>{value}</p>
    </div>
  )
}
