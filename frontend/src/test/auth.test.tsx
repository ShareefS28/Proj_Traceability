import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, waitFor, act } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { AuthProvider, useAuth } from '../auth/AuthContext'
import { ProtectedRoute } from '../auth/ProtectedRoute'

// Mock the API client
vi.mock('../lib/api', () => ({
  apiClient: {
    get: vi.fn(),
    post: vi.fn(),
  },
  ApiClientError: class extends Error {
    code: string
    constructor(code: string, message: string) {
      super(message)
      this.code = code
    }
  },
}))

import { apiClient } from '../lib/api'

const mockUser = {
  id: 1,
  email: 'test@example.com',
  name: 'Test User',
  role_id: 1,
  role: {
    id: 1,
    name: 'admin',
    description: 'Admin',
    permissions: [{ id: 1, module: 'users', action: 'read', description: '' }],
  },
  created_at: '2024-01-01',
  updated_at: '2024-01-01',
}

function TestConsumer() {
  const { user, loading } = useAuth()
  if (loading) return <div>Loading...</div>
  return <div>{user ? `Hello ${user.name}` : 'Not logged in'}</div>
}

describe('AuthContext', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('shows loading then user after /api/me succeeds', async () => {
    vi.mocked(apiClient.get).mockResolvedValue({ data: mockUser })

    render(
      <MemoryRouter>
        <AuthProvider><TestConsumer /></AuthProvider>
      </MemoryRouter>
    )

    expect(screen.getByText('Loading...')).toBeInTheDocument()
    await waitFor(() => expect(screen.getByText('Hello Test User')).toBeInTheDocument())
  })

  it('shows not logged in when /api/me fails', async () => {
    vi.mocked(apiClient.get).mockRejectedValue(new Error('401'))

    render(
      <MemoryRouter>
        <AuthProvider><TestConsumer /></AuthProvider>
      </MemoryRouter>
    )

    await waitFor(() => expect(screen.getByText('Not logged in')).toBeInTheDocument())
  })

  it('clears user on auth:session-expired event', async () => {
    vi.mocked(apiClient.get).mockResolvedValue({ data: mockUser })

    render(
      <MemoryRouter>
        <AuthProvider><TestConsumer /></AuthProvider>
      </MemoryRouter>
    )

    await waitFor(() => expect(screen.getByText('Hello Test User')).toBeInTheDocument())

    act(() => {
      window.dispatchEvent(new CustomEvent('auth:session-expired'))
    })

    await waitFor(() => expect(screen.getByText('Not logged in')).toBeInTheDocument())
  })
})

describe('ProtectedRoute', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('renders children when user is authenticated', async () => {
    vi.mocked(apiClient.get).mockResolvedValue({ data: mockUser })

    render(
      <MemoryRouter>
        <AuthProvider>
          <ProtectedRoute><div>Secret Content</div></ProtectedRoute>
        </AuthProvider>
      </MemoryRouter>
    )

    await waitFor(() => expect(screen.getByText('Secret Content')).toBeInTheDocument())
  })

  it('redirects to login when not authenticated', async () => {
    vi.mocked(apiClient.get).mockRejectedValue(new Error('401'))

    render(
      <MemoryRouter initialEntries={['/dashboard']}>
        <AuthProvider>
          <ProtectedRoute><div>Secret Content</div></ProtectedRoute>
        </AuthProvider>
      </MemoryRouter>
    )

    await waitFor(() => expect(screen.queryByText('Secret Content')).not.toBeInTheDocument())
  })

  it('shows Access Denied when user lacks permission', async () => {
    vi.mocked(apiClient.get).mockResolvedValue({ data: mockUser })

    render(
      <MemoryRouter>
        <AuthProvider>
          <ProtectedRoute module="settings" action="delete">
            <div>Admin Only</div>
          </ProtectedRoute>
        </AuthProvider>
      </MemoryRouter>
    )

    await waitFor(() => expect(screen.getByText('Access Denied')).toBeInTheDocument())
  })

  it('renders when user has matching permission', async () => {
    vi.mocked(apiClient.get).mockResolvedValue({ data: mockUser })

    render(
      <MemoryRouter>
        <AuthProvider>
          <ProtectedRoute module="users" action="read">
            <div>Users Page</div>
          </ProtectedRoute>
        </AuthProvider>
      </MemoryRouter>
    )

    await waitFor(() => expect(screen.getByText('Users Page')).toBeInTheDocument())
  })
})
