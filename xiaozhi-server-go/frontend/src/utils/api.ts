import axios, { AxiosResponse } from 'axios'
import type { ApiResponse } from '../types/api'

const api = axios.create({
  baseURL: '/api',
  timeout: 10000,
})

// Request interceptor
api.interceptors.request.use(
  (config) => {
    // Add auth token if available
    const token = localStorage.getItem('token')
    if (token) {
      config.headers.Authorization = `Bearer ${token}`
    }
    return config
  },
  (error) => {
    return Promise.reject(error)
  }
)

// Response interceptor
api.interceptors.response.use(
  (response: AxiosResponse) => {
    // Backend returns { status: "ok", data: ... } format
    // Return the data directly (which is ApiResponse<T>)
    // We need to cast it back to AxiosResponse for the interceptor, but the wrapper functions will extract the data
    return response.data as any
  },
  (error) => {
    if (error.response?.status === 401) {
      // Handle unauthorized
      localStorage.removeItem('token')
      // Don't redirect if already on login page
      if (!window.location.pathname.includes('login')) {
        window.location.href = '/login'
      }
    }
    return Promise.reject(error)
  }
)

// Type-safe wrapper functions
// The interceptor returns response.data directly, so we cast it to ApiResponse<T>
export const apiGet = <T = any>(url: string, config?: any): Promise<ApiResponse<T>> => {
  return api.get(url, config) as unknown as Promise<ApiResponse<T>>
}

export const apiPost = <T = any>(url: string, data?: any, config?: any): Promise<ApiResponse<T>> => {
  return api.post(url, data, config) as unknown as Promise<ApiResponse<T>>
}

export const apiPut = <T = any>(url: string, data?: any, config?: any): Promise<ApiResponse<T>> => {
  return api.put(url, data, config) as unknown as Promise<ApiResponse<T>>
}

export const apiDelete = <T = any>(url: string, config?: any): Promise<ApiResponse<T>> => {
  return api.delete(url, config) as unknown as Promise<ApiResponse<T>>
}

export default api

