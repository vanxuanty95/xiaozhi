import { apiGet, apiPost, apiPut, apiDelete } from '../utils/api'

export type ProviderType = 'ASR' | 'LLM' | 'TTS' | 'VLLLM'

export interface ProviderItem {
  name: string
  type: ProviderType
  data: any
  raw?: string
}

const parseJSON = (val: string) => {
  try {
    return JSON.parse(val)
  } catch {
    return val
  }
}

export const providerService = {
  // Backend returns map: { name: "<json string>" }
  getByType: async (type: ProviderType): Promise<ProviderItem[]> => {
    const res = await apiGet<Record<string, string>>(`/user/providers/${type}`)
    const map = res.data || {}
    return Object.entries(map).map(([name, raw]) => ({
      name,
      type,
      raw,
      data: typeof raw === 'string' ? parseJSON(raw) : raw,
    }))
  },
  create: async (payload: { type: ProviderType; name: string; data: any }) => {
    await apiPost(`/user/providers/create`, payload)
  },
  update: async (type: ProviderType, name: string, data: any) => {
    await apiPut(`/user/providers/${type}/${name}`, { data })
  },
  delete: async (type: ProviderType, name: string) => {
    await apiDelete(`/user/providers/${type}/${name}`)
  },
}


