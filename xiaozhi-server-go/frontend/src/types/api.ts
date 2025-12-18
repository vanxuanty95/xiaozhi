// API response types
export interface ApiResponse<T = any> {
  status: 'ok' | 'error'
  message?: string
  data?: T
}

export interface LoginResponse {
  token: string
  user_id: number
  username: string
  email?: string
  role?: string
}

