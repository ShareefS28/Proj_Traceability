import { PieChart, Pie, Cell, Tooltip, ResponsiveContainer } from 'recharts'

interface StatusChartProps {
  title: string
  data: Record<string, number>
}

const PIE_COLORS = ['#3B82F6', '#10B981', '#F59E0B', '#EF4444', '#9CA3AF', '#8B5CF6', '#92400E', '#6366F1']

export function StatusChart({ title, data }: StatusChartProps) {
  const chartData = Object.entries(data ?? {}).map(([name, value]) => ({ name, value }))

  return (
    <div style={{ background: '#fff', borderRadius: 8, boxShadow: '0 1px 3px rgba(0,0,0,0.1)', padding: 20 }}>
      <h3 style={{ margin: '0 0 12px', fontSize: 16, fontWeight: 600 }}>{title}</h3>
      <ResponsiveContainer width="100%" height={200}>
        <PieChart>
          <Pie data={chartData} cx="50%" cy="50%" innerRadius={50} outerRadius={80} dataKey="value" nameKey="name">
            {chartData.map((_entry, i) => (
              <Cell key={`cell-${i}`} fill={PIE_COLORS[i % PIE_COLORS.length]} />
            ))}
          </Pie>
          <Tooltip />
        </PieChart>
      </ResponsiveContainer>
    </div>
  )
}
