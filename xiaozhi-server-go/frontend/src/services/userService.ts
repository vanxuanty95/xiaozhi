import api from '../utils/api'

export interface UserProfile {
  user_id: number
  username: string
  nickname: string
  head_img: string
  email: string
  created_at: string
  updated_at: string
}

export interface SystemSummary {
  totle_users: number
  totle_agents: number
  totle_devices: number
  online_users: number
  session_devices: number
  system_memory_use: string
  system_cpu_use: string
}

export const userService = {
  getProfile: async (): Promise<UserProfile> => {
    const response = await api.get('/user/profile')
    return response.data
  },

  updateProfile: async (data: Partial<UserProfile>): Promise<void> => {
    await api.put('/user/profile', data)
  },

  getSummary: async (): Promise<SystemSummary> => {
    const response = await api.get('/user/summary')
    return response.data
  },
}

