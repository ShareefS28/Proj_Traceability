import { ReactNode } from 'react'

interface PageHeaderProps {
  subtitle?: string
  action?: ReactNode
}

/**
 * PageHeader renders a page's subtitle on the left and an optional
 * action (typically a Button) on the right. Matches the layout used
 * across all list pages (Users, Roles, Farmers, Farms, Vendors, Factories,
 * Approvals).
 */
export function PageHeader({ subtitle, action }: PageHeaderProps) {
  return (
    <div
      style={{
        display: 'flex',
        justifyContent: 'space-between',
        alignItems: 'center',
        marginBottom: 20,
      }}
    >
      {subtitle ? <p style={{ color: '#6C757D' }}>{subtitle}</p> : <div />}
      {action}
    </div>
  )
}
