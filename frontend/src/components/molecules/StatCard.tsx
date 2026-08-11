interface StatCardProps {
  icon: string
  color: 'green' | 'blue' | 'orange' | 'red'
  value: string
  label: string
}

export function StatCard({ icon, color, value, label }: StatCardProps) {
  return (
    <div className="stat-card">
      <div className={`stat-icon ${color}`}>
        <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" aria-hidden="true">
          <path d={icon} />
        </svg>
      </div>
      <div>
        <div className="stat-value">{value}</div>
        <div className="stat-label">{label}</div>
      </div>
    </div>
  )
}
