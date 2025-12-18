import { apiGet, apiPost, apiPut, apiDelete } from '../utils/api'

// Application Configuration
export interface ApplicationConfig {
  enableMCPFilter: boolean
  quickReply: boolean
  saveTtsAudio: boolean
  saveUserAudio: boolean
  saveConversationWithAudio: boolean
  conversationAudioDir: string
}

// Auth Configuration
export interface AuthConfig {
  token: string
  expiry: number
}

// Transport Configuration
export interface TransportConfig {
  type: 'websocket' | 'mqtt_udp'
  enabled: boolean
  config: any // JSON object
}

// Web Configuration
export interface WebConfig {
  enabled?: boolean
  port: number
  staticDir: string
  websocket: string
  visionUrl: string
  activateText: string
}

// Log Configuration
export interface LogConfig {
  logLevel: string
  logDir: string
  logFile: string
}

// Role Configuration
export interface RoleConfig {
  name: string
  description: string
  enabled: boolean
}

// Quick Reply Word
export interface QuickReplyWord {
  word: string
  enabled: boolean
  order?: number
}

// Local MCP Function
export interface LocalMCPFunction {
  functionName: string
  description: string
  enabled: boolean
}

// Exit Command
export interface ExitCommand {
  command: string
  enabled: boolean
}

export const systemConfigService = {
  // Application Configuration
  getApplicationConfig: async (): Promise<ApplicationConfig> => {
    const response = await apiGet<ApplicationConfig>('/admin/config/application')
    return response.data!
  },

  updateApplicationConfig: async (config: ApplicationConfig): Promise<void> => {
    await apiPut('/admin/config/application', config)
  },

  // Auth Configuration
  getAuthConfig: async (): Promise<AuthConfig> => {
    const response = await apiGet<AuthConfig>('/admin/config/auth')
    return response.data!
  },

  updateAuthConfig: async (config: AuthConfig): Promise<void> => {
    await apiPut('/admin/config/auth', config)
  },

  // Transport Configuration
  getTransportConfig: async (): Promise<TransportConfig[]> => {
    const response = await apiGet<TransportConfig[]>('/admin/config/transport')
    return response.data!
  },

  updateTransportConfig: async (configs: TransportConfig[]): Promise<void> => {
    await apiPut('/admin/config/transport', configs)
  },

  // Web Configuration
  getWebConfig: async (): Promise<WebConfig> => {
    const response = await apiGet<WebConfig>('/admin/config/web')
    return response.data!
  },

  updateWebConfig: async (config: WebConfig): Promise<void> => {
    await apiPut('/admin/config/web', config)
  },

  // Log Configuration
  getLogConfig: async (): Promise<LogConfig> => {
    const response = await apiGet<LogConfig>('/admin/config/log')
    return response.data!
  },

  updateLogConfig: async (config: LogConfig): Promise<void> => {
    await apiPut('/admin/config/log', config)
  },

  // Role Configuration
  getRoleConfigs: async (): Promise<RoleConfig[]> => {
    const response = await apiGet<RoleConfig[]>('/admin/config/roles')
    return response.data!
  },

  createRoleConfig: async (config: RoleConfig): Promise<void> => {
    await apiPost('/admin/config/roles', config)
  },

  updateRoleConfig: async (id: string, config: RoleConfig): Promise<void> => {
    await apiPut(`/admin/config/roles/${id}`, config)
  },

  deleteRoleConfig: async (id: string): Promise<void> => {
    await apiDelete(`/admin/config/roles/${id}`)
  },

  // Quick Reply Words
  getQuickReplyWords: async (): Promise<QuickReplyWord[]> => {
    const response = await apiGet<QuickReplyWord[]>('/admin/config/quick-reply')
    return response.data!
  },

  createQuickReplyWord: async (word: QuickReplyWord): Promise<void> => {
    await apiPost('/admin/config/quick-reply', word)
  },

  updateQuickReplyWord: async (id: string, word: QuickReplyWord): Promise<void> => {
    await apiPut(`/admin/config/quick-reply/${id}`, word)
  },

  deleteQuickReplyWord: async (id: string): Promise<void> => {
    await apiDelete(`/admin/config/quick-reply/${id}`)
  },

  // MCP Functions
  getMCPFunctions: async (): Promise<LocalMCPFunction[]> => {
    const response = await apiGet<LocalMCPFunction[]>('/admin/config/mcp-functions')
    return response.data!
  },

  createMCPFunction: async (func: LocalMCPFunction): Promise<void> => {
    await apiPost('/admin/config/mcp-functions', func)
  },

  updateMCPFunction: async (id: string, func: LocalMCPFunction): Promise<void> => {
    await apiPut(`/admin/config/mcp-functions/${id}`, func)
  },

  deleteMCPFunction: async (id: string): Promise<void> => {
    await apiDelete(`/admin/config/mcp-functions/${id}`)
  },

  // Exit Commands
  getExitCommands: async (): Promise<ExitCommand[]> => {
    const response = await apiGet<ExitCommand[]>('/admin/config/exit-commands')
    return response.data!
  },

  createExitCommand: async (command: ExitCommand): Promise<void> => {
    await apiPost('/admin/config/exit-commands', command)
  },

  updateExitCommand: async (id: string, command: ExitCommand): Promise<void> => {
    await apiPut(`/admin/config/exit-commands/${id}`, command)
  },

  deleteExitCommand: async (id: string): Promise<void> => {
    await apiDelete(`/admin/config/exit-commands/${id}`)
  },

  // MCP Server Configuration
  getMCPServers: async (): Promise<any> => {
    const response = await apiGet<any>('/admin/config/mcp-servers')
    return response.data!
  },

  updateMCPServers: async (config: any): Promise<void> => {
    await apiPut('/admin/config/mcp-servers', config)
  },

  // MCP Tools
  getMCPTools: async (): Promise<MCPTool[]> => {
    const response = await apiGet<MCPTool[]>('/admin/config/mcp-tools')
    return response.data!
  },
}

// MCP Tool
export interface MCPTool {
  name: string
  description: string
  category: 'mcp' | 'local'
}

