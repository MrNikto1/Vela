
const BASE_URL = ''

let apiLogCallback: ((entry: { method: string; url: string; status?: number; request?: Record<string, unknown>; response?: Record<string, unknown> | string; duration: number; error?: string }) => void) | null = null

export function setApiLogCallback(cb: typeof apiLogCallback) {
  apiLogCallback = cb
}

export class ApiClient {
  private token: string | null = null

  setToken(token: string | null) {
    this.token = token
  }

  private async request<T>(method: string, path: string, body?: Record<string, unknown>): Promise<T> {
    const start = Date.now()
    const url = `${BASE_URL}${path}`
    const headers: Record<string, string> = { 'Content-Type': 'application/json' }
    if (this.token) headers['Authorization'] = `Bearer ${this.token}`

    try {
      const res = await fetch(url, {
        method,
        headers,
        body: body ? JSON.stringify(body) : undefined,
      })

      const duration = Date.now() - start
      let data: Record<string, unknown> | string
      const contentType = res.headers.get('content-type')
      if (contentType?.includes('application/json')) {
        data = await res.json()
      } else {
        data = await res.text()
      }

      apiLogCallback?.({ method, url, status: res.status, request: body, response: data, duration })

      if (!res.ok) {
        const errData = data as Record<string, unknown>
        throw new Error((errData.message as string) || `HTTP ${res.status}`)
      }

      return data as T
    } catch (err) {
      const duration = Date.now() - start
      apiLogCallback?.({ method, url, request: body, duration, error: err instanceof Error ? err.message : String(err) })
      throw err
    }
  }

  async get<T>(path: string): Promise<T> {
    return this.request<T>('GET', path)
  }

  async post<T>(path: string, body: Record<string, unknown>): Promise<T> {
    return this.request<T>('POST', path, body)
  }

  async patch<T>(path: string, body: Record<string, unknown>): Promise<T> {
    return this.request<T>('PATCH', path, body)
  }
}

export const apiClient = new ApiClient()
