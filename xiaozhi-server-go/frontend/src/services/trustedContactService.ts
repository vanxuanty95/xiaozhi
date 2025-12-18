import api from '../utils/api'

export interface TrustedContact {
  id: number
  userId: number
  name: string
  email: string
  aliases: string
  createdAt: string
  updatedAt: string
}

export interface UpsertTrustedContactRequest {
  name: string
  email: string
  aliases?: string
}

export const trustedContactService = {
  list: async (): Promise<TrustedContact[]> => {
    const res = await api.get('/user/trusted-contacts')
    return res.data
  },

  create: async (data: UpsertTrustedContactRequest): Promise<TrustedContact> => {
    const res = await api.post('/user/trusted-contacts', data)
    return res.data
  },

  update: async (id: number, data: UpsertTrustedContactRequest): Promise<TrustedContact> => {
    const res = await api.put(`/user/trusted-contacts/${id}`, data)
    return res.data
  },

  remove: async (id: number): Promise<void> => {
    await api.delete(`/user/trusted-contacts/${id}`)
  },
}


