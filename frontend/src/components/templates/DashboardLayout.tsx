import { ReactNode } from 'react'
import { Sidebar, Header } from '../organisms'

interface DashboardLayoutProps {
  title: string
  children: ReactNode
}

export function DashboardLayout({ title, children }: DashboardLayoutProps) {
  return (
    <>
      <Sidebar />
      <Header title={title} />
      <main className="main-content">{children}</main>
    </>
  )
}
