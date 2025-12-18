import api from '../utils/api'

export interface Device {
  id: number
  name: string
  deviceId: string
  clientId: string
  agentID?: number
  userID?: number
  online: boolean
  authStatus: string
  version: string
  boardType: string
  chipModelName: string
  registerTimeV2: string
  lastActiveTimeV2: string
  createdAt?: string
  updatedAt?: string
}

export interface DeviceBindRequest {
  authCode: number
  agentID?: number // Optional: agent can be assigned later via edit
}

export interface Conversation {
  id: number
  conversationId: string
  agentID: number
  userID: number
  dialog?: string
  createdAt: string
  updatedAt: string
}

export interface ConversationData {
  dialog: any[]
  audio_files?: string[]
}

export const deviceService = {
  list: async (): Promise<Device[]> => {
    const response = await api.get('/user/device/list')
    return response.data || []
  },

  get: async (id: string): Promise<Device> => {
    const response = await api.get(`/user/device/${id}`)
    return response.data
  },

  update: async (id: string, data: Partial<Device>): Promise<Device> => {
    const response = await api.put(`/user/device/${id}`, data)
    return response.data
  },

  delete: async (deviceID: string): Promise<void> => {
    await api.delete('/user/device', { data: { deviceID } })
  },

  bind: async (data: DeviceBindRequest): Promise<Device> => {
    const response = await api.post('/user/device/bind', data)
    return response.data
  },

  getConversations: async (deviceId: string): Promise<Conversation[]> => {
    const response = await api.get(`/user/device/${deviceId}/conversations`)
    return response.data || []
  },
}

