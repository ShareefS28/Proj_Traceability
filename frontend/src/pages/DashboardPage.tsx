import { useState, useEffect } from 'react'
import { useNavigate } from 'react-router-dom'
import { apiClient } from '../lib/api'
import { useI18n } from '../i18n'
import { DashboardLayout } from '../components/templates'
import { KpiCard, StatusChart, RiskChart } from '../components/molecules'
import { FarmMap, RecentActivityList } from '../components/organisms'
import type { FarmMapPoint } from '../components/organisms/FarmMap'
import type { ActivityEvent } from '../components/organisms/RecentActivityList'

interface DashboardStats {
  total_farms: number
  active_rubber: number
  pending_verification: number
  high_risk: number
  non_rubber: number
  pending_approvals: number
  by_status: Record<string, number>
  by_risk: Record<string, number>
  recent_events: ActivityEvent[]
  farms_with_coords: FarmMapPoint[]
}

export function DashboardPage() {
  const { t } = useI18n()
  const navigate = useNavigate()
  const [stats, setStats] = useState<DashboardStats | null>(null)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    apiClient
      .get<{ data: DashboardStats }>('/api/dashboard/stats')
      .then((res) => setStats(res.data))
      .catch(() => {})
      .finally(() => setLoading(false))
  }, [])

  if (loading) {
    return (
      <DashboardLayout title={t.dashboardTitle}>
        <div style={{ display: 'flex', justifyContent: 'center', alignItems: 'center', height: 300 }}>
          <p style={{ color: '#6B7280', fontSize: 16 }}>{t.loading}</p>
        </div>
      </DashboardLayout>
    )
  }

  if (!stats) {
    return (
      <DashboardLayout title={t.dashboardTitle}>
        <p style={{ color: '#EF4444' }}>{t.failedToLoad}</p>
      </DashboardLayout>
    )
  }

  const kpis = [
    { title: t.kpiAllFarms, value: stats.total_farms, color: '#3B82F6', path: '/farms' },
    { title: t.kpiActiveRubber, value: stats.active_rubber, color: '#10B981', path: '/farms' },
    { title: t.kpiPendingVerification, value: stats.pending_verification, color: '#F59E0B', path: '/farms' },
    { title: t.kpiHighRisk, value: stats.high_risk, color: '#EF4444', path: '/farms' },
    { title: t.kpiNonRubber, value: stats.non_rubber, color: '#6B7280', path: '/farms' },
    { title: t.kpiPendingApprovals, value: stats.pending_approvals, color: '#F97316', path: '/approvals' },
  ]

  return (
    <DashboardLayout title={t.dashboardTitle}>
      <p style={{ color: '#6B7280', marginBottom: 20 }}>{t.dashboardSubtitle}</p>

      {/* KPI Cards */}
      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(3, 1fr)', gap: 16, marginBottom: 24 }}>
        {kpis.map((kpi) => (
          <KpiCard
            key={kpi.title}
            title={kpi.title}
            value={kpi.value}
            color={kpi.color}
            onClick={() => navigate(kpi.path)}
          />
        ))}
      </div>

      {/* Map + Charts */}
      <div style={{ display: 'grid', gridTemplateColumns: '2fr 1fr', gap: 16, marginBottom: 24 }}>
        <FarmMap title={t.mapFarmLocations} farms={stats.farms_with_coords ?? []} />
        <div style={{ display: 'grid', gap: 16 }}>
          <StatusChart title={t.chartFarmsByStatus} data={stats.by_status} />
          <RiskChart title={t.chartFarmsByRisk} data={stats.by_risk} />
        </div>
      </div>

      {/* Recent Activity */}
      <RecentActivityList title={t.recentActivity} events={stats.recent_events ?? []} />
    </DashboardLayout>
  )
}
