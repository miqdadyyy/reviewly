import axios from "axios"

export interface ApiError {
  httpCode: number
  message: string
}

interface ApiEnvelope<T> {
  data: T
  message: string
}

const instance = axios.create({
  baseURL: "/api/v1",
  headers: { "Content-Type": "application/json" },
})

instance.interceptors.response.use(
  (response) => {
    const envelope = response.data as ApiEnvelope<unknown>
    return envelope.data as unknown as typeof response
  },
  (error: unknown) => {
    if (axios.isAxiosError(error)) {
      const apiErr: ApiError = {
        httpCode: error.response?.status ?? 0,
        message:
          (error.response?.data as ApiEnvelope<unknown> | undefined)
            ?.message ?? error.message,
      }
      return Promise.reject(apiErr)
    }
    const apiErr: ApiError = {
      httpCode: 0,
      message: error instanceof Error ? error.message : String(error),
    }
    return Promise.reject(apiErr)
  },
)

export function apiGet<T>(url: string): Promise<T> {
  return instance.get(url) as unknown as Promise<T>
}

export function apiPost<T>(url: string, body?: unknown): Promise<T> {
  return instance.post(url, body) as unknown as Promise<T>
}

export function apiPut<T>(url: string, body?: unknown): Promise<T> {
  return instance.put(url, body) as unknown as Promise<T>
}

export function apiDelete<T = void>(url: string): Promise<T> {
  return instance.delete(url) as unknown as Promise<T>
}
