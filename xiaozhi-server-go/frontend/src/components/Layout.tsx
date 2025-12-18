import { useEffect, useMemo } from 'react'
import { Layout, Menu, Button, Select } from 'antd'
import { useNavigate, useLocation } from 'react-router-dom'
import {
  DashboardOutlined,
  RobotOutlined,
  MobileOutlined,
  UserOutlined,
  SettingOutlined,
  LogoutOutlined,
  CloudServerOutlined,
} from '@ant-design/icons'
import type { MenuProps } from 'antd'
import { useI18n } from '../i18n'

const { Header, Content, Sider } = Layout

interface AppLayoutProps {
  children: React.ReactNode
}

export default function AppLayout({ children }: AppLayoutProps) {
  const navigate = useNavigate()
  const location = useLocation()
  const { t, language, setLanguage } = useI18n()
  const userRole = localStorage.getItem('role') || 'user'

  const menuItems: MenuProps['items'] = useMemo(
    () => {
      const items: MenuProps['items'] = [
        {
          key: '/',
          icon: <DashboardOutlined />,
          label: t('dashboard'),
        },
        {
          key: '/agents',
          icon: <RobotOutlined />,
          label: t('agents'),
        },
        {
          key: '/devices',
          icon: <MobileOutlined />,
          label: t('devices'),
        },
        {
          key: '/users',
          icon: <UserOutlined />,
          label: t('users'),
        },
      ]

      // Only show providers and settings for admin
      if (userRole === 'admin') {
        items.push(
          {
            key: '/providers',
            icon: <CloudServerOutlined />,
            label: t('providers'),
          },
          {
            key: '/settings',
            icon: <SettingOutlined />,
            label: t('settings'),
          }
        )
      }

      return items
    },
    [t, userRole],
  )

  useEffect(() => {
    // Check if user is authenticated
    const token = localStorage.getItem('token')
    if (!token) {
      navigate('/login')
    }
  }, [navigate])

  // Don't render if not authenticated
  if (!localStorage.getItem('token')) {
    return null
  }

  return (
    <Layout style={{ minHeight: '100vh' }}>
      <Sider collapsible>
        <div style={{ 
          height: 32, 
          margin: 16, 
          background: 'rgba(255, 255, 255, 0.3)',
          borderRadius: 4,
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'center',
          color: 'white',
          fontWeight: 'bold',
        }}>
          Xiaozhi
        </div>
        <Menu
          theme="dark"
          mode="inline"
          selectedKeys={[location.pathname]}
          items={menuItems}
          onClick={({ key }) => navigate(key)}
        />
      </Sider>
      <Layout>
        <Header style={{ 
          padding: '0 24px', 
          background: '#fff',
          boxShadow: '0 2px 8px rgba(0,0,0,0.1)',
          display: 'flex',
          justifyContent: 'space-between',
          alignItems: 'center',
        }}>
          <h2 style={{ margin: 0 }}>{t('adminDashboard')}</h2>
          <div style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
            <Select
              size="small"
              value={language}
              onChange={(val) => setLanguage(val as 'en' | 'vi')}
              options={[
                { value: 'en', label: 'English' },
                { value: 'vi', label: 'Tiếng Việt' },
              ]}
              style={{ width: 120 }}
            />
            <span style={{ marginRight: 16 }}>
              {localStorage.getItem('username') || 'User'}
            </span>
            <Button
              type="text"
              icon={<LogoutOutlined />}
              onClick={() => {
                localStorage.removeItem('token')
                localStorage.removeItem('user_id')
                localStorage.removeItem('username')
                localStorage.removeItem('role')
                navigate('/login')
              }}
            >
              {t('logout')}
            </Button>
          </div>
        </Header>
        <Content style={{ margin: '24px 16px', padding: 24, background: '#fff' }}>
          {children}
        </Content>
      </Layout>
    </Layout>
  )
}

