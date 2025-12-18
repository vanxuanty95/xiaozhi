import React, { createContext, useContext, useEffect, useMemo, useState } from 'react'
import enUS from 'antd/locale/en_US'
import viVN from 'antd/locale/vi_VN'

type Language = 'en' | 'vi'

type Translations = Record<string, { en: string; vi: string }>

const translations: Translations = {
  dashboard: { en: 'Dashboard', vi: 'Bảng điều khiển' },
  agents: { en: 'Agents', vi: 'Tác nhân' },
  devices: { en: 'Devices', vi: 'Thiết bị' },
  users: { en: 'Users', vi: 'Người dùng' },
  settings: { en: 'Settings', vi: 'Cài đặt' },
  providers: { en: 'Providers', vi: 'Nhà cung cấp' },
  logout: { en: 'Logout', vi: 'Đăng xuất' },
  adminDashboard: { en: 'Admin Dashboard', vi: 'Bảng điều khiển quản trị' },
  create: { en: 'Create', vi: 'Tạo mới' },
  edit: { en: 'Edit', vi: 'Chỉnh sửa' },
  delete: { en: 'Delete', vi: 'Xóa' },
  save: { en: 'Save', vi: 'Lưu' },
  name: { en: 'Name', vi: 'Tên' },
  type: { en: 'Type', vi: 'Loại' },
  data: { en: 'Data (JSON)', vi: 'Dữ liệu (JSON)' },
}

type I18nContextValue = {
  language: Language
  setLanguage: (lang: Language) => void
  t: (key: keyof typeof translations) => string
  antdLocale: typeof enUS | typeof viVN
}

const I18nContext = createContext<I18nContextValue | null>(null)

const STORAGE_KEY = 'app_lang'

export const I18nProvider: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  const [language, setLanguage] = useState<Language>('en')

  useEffect(() => {
    const stored = localStorage.getItem(STORAGE_KEY) as Language | null
    if (stored === 'en' || stored === 'vi') {
      setLanguage(stored)
    }
  }, [])

  const updateLanguage = (lang: Language) => {
    setLanguage(lang)
    localStorage.setItem(STORAGE_KEY, lang)
  }

  const value = useMemo<I18nContextValue>(() => {
    const antdLocale = language === 'vi' ? viVN : enUS
    const t = (key: keyof typeof translations) => translations[key]?.[language] || key
    return { language, setLanguage: updateLanguage, t, antdLocale }
  }, [language])

  return <I18nContext.Provider value={value}>{children}</I18nContext.Provider>
}

export const useI18n = () => {
  const ctx = useContext(I18nContext)
  if (!ctx) {
    throw new Error('useI18n must be used within I18nProvider')
  }
  return ctx
}


