import { BrowserRouter, Routes, Route } from 'react-router-dom'
import { AuthProvider } from './auth/AuthContext'
import { ProtectedRoute } from './auth/ProtectedRoute'
import { ToastProvider } from './components/organisms'
import { I18nProvider } from './i18n'
import { LoginPage } from './pages/LoginPage'
import { DashboardPage } from './pages/DashboardPage'
import { UsersPage } from './pages/UsersPage'
import { RolesPage } from './pages/RolesPage'
import { FarmersPage } from './pages/FarmersPage'
import { FarmsPage } from './pages/FarmsPage'
import { FarmDetailPage } from './pages/FarmDetailPage'
import { ApprovalQueuePage } from './pages/ApprovalQueuePage'
import { VendorsPage } from './pages/VendorsPage'
import { FactoriesPage } from './pages/FactoriesPage'
import './index.css'

export default function App() {
  return (
    <BrowserRouter>
      <I18nProvider>
        <ToastProvider>
          <AuthProvider>
            <Routes>
              <Route path="/login" element={<LoginPage />} />
              <Route path="/" element={<ProtectedRoute><DashboardPage /></ProtectedRoute>} />
              <Route path="/users" element={<ProtectedRoute module="users" action="read"><UsersPage /></ProtectedRoute>} />
              <Route path="/roles" element={<ProtectedRoute module="roles" action="read"><RolesPage /></ProtectedRoute>} />
              <Route path="/farmers" element={<ProtectedRoute module="farm_lifecycle" action="read"><FarmersPage /></ProtectedRoute>} />
              <Route path="/farms" element={<ProtectedRoute module="farm_lifecycle" action="read"><FarmsPage /></ProtectedRoute>} />
              <Route path="/farms/:id" element={<ProtectedRoute module="farm_lifecycle" action="read"><FarmDetailPage /></ProtectedRoute>} />
              <Route path="/approvals" element={<ProtectedRoute module="farm_lifecycle" action="read"><ApprovalQueuePage /></ProtectedRoute>} />
              <Route path="/vendors" element={<ProtectedRoute module="traceability" action="read"><VendorsPage /></ProtectedRoute>} />
              <Route path="/factories" element={<ProtectedRoute module="settings" action="read"><FactoriesPage /></ProtectedRoute>} />
            </Routes>
          </AuthProvider>
        </ToastProvider>
      </I18nProvider>
    </BrowserRouter>
  )
}
