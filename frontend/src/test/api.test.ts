import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { apiClient, ApiClientError } from '../lib/api'

describe('apiClient', () => {
  beforeEach(() => {
    vi.stubGlobal('fetch', vi.fn())
  })
  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('sends requests to relative paths', async () => {
    const mockFetch = vi.fn().mockResolvedValue({
      ok: true,
      status: 200,
      json: () => Promise.resolve({ data: { id: 1 } }),
    })
    vi.stubGlobal('fetch', mockFetch)

    await apiClient.get('/api/me')

    expect(mockFetch).toHaveBeenCalledWith('/api/me', expect.objectContaining({
      headers: expect.objectContaining({ 'Content-Type': 'application/json' }),
    }))
  })

  it('throws ApiClientError on non-200 response', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue({
      ok: false,
      status: 400,
      json: () => Promise.resolve({ error: { code: '400001007', message: 'invalid request body' } }),
    }))

    await expect(apiClient.get('/api/me')).rejects.toThrow(ApiClientError)
  })

  it('attempts refresh on 401 then retries', async () => {
    let callCount = 0
    vi.stubGlobal('fetch', vi.fn().mockImplementation((url: string) => {
      if (url.includes('/auth/refresh')) {
        return Promise.resolve({ ok: true, json: () => Promise.resolve({ data: { message: 'refreshed' } }) })
      }
      callCount++
      if (callCount === 1) {
        return Promise.resolve({ ok: false, status: 401, json: () => Promise.resolve({ error: { code: '401001005', message: 'expired' } }) })
      }
      return Promise.resolve({ ok: true, json: () => Promise.resolve({ data: { id: 1 } }) })
    }))

    const result = await apiClient.get('/api/me')
    expect(result).toEqual({ data: { id: 1 } })
  })

  it('dispatches session-expired when refresh fails', async () => {
    const handler = vi.fn()
    window.addEventListener('auth:session-expired', handler)

    vi.stubGlobal('fetch', vi.fn().mockImplementation((url: string) => {
      if (url.includes('/auth/refresh')) {
        return Promise.resolve({ ok: false, status: 401, json: () => Promise.resolve({ error: { code: '401002002', message: 'expired' } }) })
      }
      return Promise.resolve({ ok: false, status: 401, json: () => Promise.resolve({ error: { code: '401001005', message: 'expired' } }) })
    }))

    await expect(apiClient.get('/api/me')).rejects.toThrow()
    expect(handler).toHaveBeenCalled()

    window.removeEventListener('auth:session-expired', handler)
  })

  it('does not refresh on login 401', async () => {
    const mockFetch = vi.fn().mockResolvedValue({
      ok: false,
      status: 401,
      json: () => Promise.resolve({ error: { code: '401001001', message: 'invalid credentials' } }),
    })
    vi.stubGlobal('fetch', mockFetch)

    await expect(apiClient.post('/auth/login', {})).rejects.toThrow()
    expect(mockFetch).toHaveBeenCalledTimes(1)
  })
})
