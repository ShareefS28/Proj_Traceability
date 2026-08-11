import { ReactNode } from 'react'

export interface TabDefinition {
  key: string
  label: string
}

interface TabsProps {
  tabs: TabDefinition[]
  active: string
  onChange: (key: string) => void
  children: ReactNode
}

/**
 * Tabs renders a horizontal tab bar with an underlined active indicator and
 * a content area below. The parent controls which tab is active — the
 * component is purely presentational.
 *
 * Example:
 *   <Tabs tabs={[{key:'events',label:t.eventTimeline}, ...]}
 *         active={tab} onChange={setTab}>
 *     {tab === 'events' && <EventsTable />}
 *     {tab === 'history' && <HistoryTable />}
 *   </Tabs>
 */
export function Tabs({ tabs, active, onChange, children }: TabsProps) {
  return (
    <div>
      <div style={{ display: 'flex', gap: 8, borderBottom: '1px solid #E9ECEF', marginBottom: 16 }}>
        {tabs.map(tab => {
          const isActive = tab.key === active
          return (
            <button
              key={tab.key}
              onClick={() => onChange(tab.key)}
              style={{
                padding: '8px 16px',
                border: 'none',
                borderBottom: isActive ? '2px solid #1B5E20' : '2px solid transparent',
                background: 'none',
                cursor: 'pointer',
                fontWeight: isActive ? 600 : 400,
                color: isActive ? '#1B5E20' : '#6C757D',
              }}
            >
              {tab.label}
            </button>
          )
        })}
      </div>
      {children}
    </div>
  )
}
