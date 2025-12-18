import api from '../utils/api'

export interface GmailOAuthStatus {
  connected: boolean
  provider?: string
}

export const gmailOAuthService = {
  getAuthorizeUrl: async (): Promise<string> => {
    const res = await api.get('/user/gmail/oauth/authorize-url')
    return res.data.auth_url
  },

  getStatus: async (): Promise<GmailOAuthStatus> => {
    const res = await api.get('/user/gmail/oauth/status')
    return res.data
  },

  disconnect: async (): Promise<void> => {
    await api.post('/user/gmail/oauth/disconnect')
  },
}


