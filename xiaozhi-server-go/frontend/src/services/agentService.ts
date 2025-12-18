import api from '../utils/api'

export interface Agent {
  id: number
  name: string
  prompt: string
  LLM: string
  language: string
  voice: string
  voiceName: string
  asrSpeed: number
  speakSpeed: number
  tone: number
  enabledTools?: string[] // Array of enabled tool names
  createdAt: string
  updatedAt: string
  deviceIDs?: number[]
}

export interface AgentCreateRequest {
  name: string
  prompt: string
  LLM: string
  language?: string
  voice?: string
  voiceName?: string
  asrSpeed?: number
  speakSpeed?: number
  tone?: number
  enabledTools?: string[] // Array of enabled tool names
}

export interface MCPTool {
  name: string
  description: string
  category: 'mcp' | 'local'
  requires?: string
  requiresConfigured?: boolean
}

export const agentService = {
  list: async (): Promise<Agent[]> => {
    const response = await api.get('/user/agent/list')
    return response.data || []
  },

  get: async (id: number): Promise<Agent> => {
    const response = await api.get(`/user/agent/${id}`)
    return response.data
  },

  create: async (data: AgentCreateRequest): Promise<Agent> => {
    const response = await api.post('/user/agent/create', data)
    return response.data
  },

  update: async (id: number, data: AgentCreateRequest): Promise<Agent> => {
    const response = await api.put(`/user/agent/${id}`, data)
    return response.data
  },

  delete: async (id: number): Promise<void> => {
    await api.delete(`/user/agent/${id}`)
  },

  // Get available MCP tools for agent configuration
  getAvailableTools: async (): Promise<MCPTool[]> => {
    const response = await api.get('/user/agent/available-tools')
    return response.data || []
  },
}

