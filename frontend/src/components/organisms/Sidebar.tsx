import { NavLink } from 'react-router-dom'
import { useAuth } from '../../auth/AuthContext'
import { useI18n } from '../../i18n'

export function Sidebar() {
  const { hasPermission } = useAuth()
  const { t } = useI18n()

  return (
    <aside className="sidebar" role="navigation" aria-label="Main navigation">
      <div className="sidebar-logo">
        <svg viewBox="0 0 36 36" fill="none" aria-hidden="true">
          <circle cx="18" cy="18" r="18" fill="#1B5E20"/>
          <path d="M18 8c-2 4-6 6-6 12a6 6 0 0012 0c0-6-4-8-6-12z" fill="#4CAF50"/>
          <path d="M18 12c-1 3-3 4-3 8a3 3 0 006 0c0-4-2-5-3-8z" fill="#A5D6A7"/>
        </svg>
        <span>STA<br/>TRACEABILITY</span>
      </div>
      <nav className="sidebar-nav">
        <NavLink to="/" end>
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" aria-hidden="true"><path d="M3 12l2-2m0 0l7-7 7 7M5 10v10a1 1 0 001 1h3m10-11l2 2m-2-2v10a1 1 0 01-1 1h-3m-6 0a1 1 0 001-1v-4a1 1 0 011-1h2a1 1 0 011 1v4a1 1 0 001 1m-6 0h6"/></svg>
          {t.navHome}
        </NavLink>
        {hasPermission('users', 'read') && (
          <NavLink to="/users">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" aria-hidden="true"><path d="M17 21v-2a4 4 0 00-4-4H5a4 4 0 00-4 4v2"/><circle cx="9" cy="7" r="4"/><path d="M23 21v-2a4 4 0 00-3-3.87m-4-12a4 4 0 010 7.75"/></svg>
            {t.navUsers}
          </NavLink>
        )}
        {hasPermission('roles', 'read') && (
          <NavLink to="/roles">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" aria-hidden="true"><path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z"/></svg>
            {t.navRoles}
          </NavLink>
        )}
        {hasPermission('farm_lifecycle', 'read') && (
          <NavLink to="/farmers">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" aria-hidden="true"><path d="M3 9l9-7 9 7v11a2 2 0 01-2 2H5a2 2 0 01-2-2z"/><polyline points="9 22 9 12 15 12 15 22"/></svg>
            {t.navFarmers}
          </NavLink>
        )}
        {hasPermission('farm_lifecycle', 'read') && (
          <NavLink to="/farms">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" aria-hidden="true"><rect x="3" y="3" width="18" height="18" rx="2"/><path d="M3 9h18M9 21V9"/></svg>
            {t.navFarms}
          </NavLink>
        )}
        {hasPermission('traceability', 'read') && (
          <NavLink to="/vendors">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" aria-hidden="true"><path d="M20 21v-2a4 4 0 00-4-4H8a4 4 0 00-4 4v2"/><circle cx="12" cy="7" r="4"/></svg>
            {t.navVendors}
          </NavLink>
        )}
        {hasPermission('settings', 'read') && (
          <NavLink to="/factories">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" aria-hidden="true"><path d="M2 20h20M4 20V10l4-2v12M12 20V4l8 4v12"/></svg>
            {t.navFactories}
          </NavLink>
        )}
        {(hasPermission('farm_lifecycle', 'read') || hasPermission('farm_lifecycle', 'approve')) && (
          <NavLink to="/approvals">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" aria-hidden="true"><path d="M9 11l3 3L22 4"/><path d="M21 12v7a2 2 0 01-2 2H5a2 2 0 01-2-2V5a2 2 0 012-2h11"/></svg>
            {t.navApprovals}
          </NavLink>
        )}
        {hasPermission('settings', 'read') && (
          <NavLink to="/settings" end>
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" aria-hidden="true"><path d="M12 15a3 3 0 100-6 3 3 0 000 6z"/><path d="M19.4 15a1.65 1.65 0 00.33 1.82l.06.06a2 2 0 010 2.83 2 2 0 01-2.83 0l-.06-.06a1.65 1.65 0 00-1.82-.33 1.65 1.65 0 00-1 1.51V21a2 2 0 01-4 0v-.09A1.65 1.65 0 009 19.4a1.65 1.65 0 00-1.82.33l-.06.06a2 2 0 01-2.83 0 2 2 0 010-2.83l.06-.06A1.65 1.65 0 004.68 15a1.65 1.65 0 00-1.51-1H3a2 2 0 010-4h.09A1.65 1.65 0 004.6 9a1.65 1.65 0 00-.33-1.82l-.06-.06a2 2 0 112.83-2.83l.06.06A1.65 1.65 0 009 4.68a1.65 1.65 0 001-1.51V3a2 2 0 014 0v.09a1.65 1.65 0 001 1.51 1.65 1.65 0 001.82-.33l.06-.06a2 2 0 012.83 2.83l-.06.06a1.65 1.65 0 00-.33 1.82V9a1.65 1.65 0 001.51 1H21a2 2 0 010 4h-.09a1.65 1.65 0 00-1.51 1z"/></svg>
            {t.navSettings}
          </NavLink>
        )}
      </nav>
      <div style={{ padding: '12px 16px', borderTop: '1px solid #E9ECEF', fontSize: '11px', color: '#6C757D' }}>
        © 2024 STA Traceability Platform
      </div>
    </aside>
  )
}
