export class ApiError extends Error {
  status: number
  detail?: string

  constructor(message: string, status: number, detail?: string) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.detail = detail
  }
}

const API_BASE_URL = '/api'
const DEFAULT_TIMEOUT_MS = 8000

async function request<T>(endpoint: string, init?: RequestInit): Promise<T> {
  const controller = new AbortController()
  const timer = window.setTimeout(() => controller.abort(), DEFAULT_TIMEOUT_MS)

  try {
    const response = await fetch(`${API_BASE_URL}${endpoint}`, {
      ...init,
      headers: {
        Accept: 'application/json',
        'Content-Type': 'application/json',
        ...init?.headers,
      },
      signal: controller.signal,
    })

    const contentType = response.headers.get('content-type') ?? ''
    const isJson = contentType.includes('application/json')
    const payload = isJson ? await response.json() : await response.text()

    if (!response.ok) {
      const errMessage =
        typeof payload === 'object' && payload !== null && 'message' in payload
          ? String((payload as Record<string, unknown>).message)
          : `Request gagal dengan status HTTP ${response.status}`
      const errDetail =
        typeof payload === 'object' && payload !== null && 'detail' in payload
          ? String((payload as Record<string, unknown>).detail)
          : undefined
      throw new ApiError(isJson ? errMessage : 'Backend gagal merespons', response.status, errDetail)
    }

    if (!isJson) throw new ApiError('Respons API bukan JSON. Periksa koneksi backend.', response.status)
    return payload as T
  } finally {
    window.clearTimeout(timer)
  }
}

export const apiClient = {
  get: <T>(endpoint: string, init?: RequestInit) =>
    request<T>(endpoint, { ...init, method: 'GET' }),
  post: <T>(endpoint: string, body: unknown, init?: RequestInit) =>
    request<T>(endpoint, {
      ...init,
      method: 'POST',
      body: JSON.stringify(body),
    }),
  put: <T>(endpoint: string, body: unknown, init?: RequestInit) =>
    request<T>(endpoint, {
      ...init,
      method: 'PUT',
      body: JSON.stringify(body),
    }),
  putFile: <T>(endpoint: string, file: File) =>
    request<T>(endpoint, {
      method: 'PUT',
      body: file,
      headers: { 'Content-Type': file.type || 'application/octet-stream' },
    }),
  url: (endpoint: string) => API_BASE_URL + endpoint,
  patch: <T>(endpoint: string, body: unknown, init?: RequestInit) =>
    request<T>(endpoint, {
      ...init,
      method: 'PATCH',
      body: JSON.stringify(body),
    }),
  delete: <T>(endpoint: string, init?: RequestInit) =>
    request<T>(endpoint, { ...init, method: 'DELETE' }),
}
