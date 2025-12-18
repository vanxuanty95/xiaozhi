import { useState, useEffect } from 'react'
import { Card, Row, Col, Statistic } from 'antd'
import {
  RobotOutlined,
  MobileOutlined,
  UserOutlined,
  CheckCircleOutlined,
} from '@ant-design/icons'
import { userService, SystemSummary } from '../services/userService'

export default function Dashboard() {
  const [summary, setSummary] = useState<SystemSummary | null>(null)
  const [loading, setLoading] = useState(false)

  useEffect(() => {
    loadSummary()
    // Refresh every 30 seconds
    const interval = setInterval(loadSummary, 30000)
    return () => clearInterval(interval)
  }, [])

  const loadSummary = async () => {
    setLoading(true)
    try {
      const data = await userService.getSummary()
      setSummary(data)
    } catch (error: any) {
      console.error('Failed to load summary:', error)
    } finally {
      setLoading(false)
    }
  }

  return (
    <div>
      <h1>Dashboard</h1>
      <Row gutter={16} style={{ marginTop: 24 }}>
        <Col span={6}>
          <Card>
            <Statistic
              title="Total Users"
              value={summary?.totle_users || 0}
              prefix={<UserOutlined />}
              loading={loading}
            />
          </Card>
        </Col>
        <Col span={6}>
          <Card>
            <Statistic
              title="Total Agents"
              value={summary?.totle_agents || 0}
              prefix={<RobotOutlined />}
              loading={loading}
            />
          </Card>
        </Col>
        <Col span={6}>
          <Card>
            <Statistic
              title="Total Devices"
              value={summary?.totle_devices || 0}
              prefix={<MobileOutlined />}
              loading={loading}
            />
          </Card>
        </Col>
        <Col span={6}>
          <Card>
            <Statistic
              title="Online Devices"
              value={summary?.online_users || 0}
              prefix={<CheckCircleOutlined />}
              valueStyle={{ color: '#3f8600' }}
              loading={loading}
            />
          </Card>
        </Col>
      </Row>

      <Row gutter={16} style={{ marginTop: 24 }}>
        <Col span={12}>
          <Card title="System Resources">
            <Row gutter={16}>
              <Col span={12}>
                <Statistic
                  title="CPU Usage"
                  value={summary?.system_cpu_use || '0%'}
                  loading={loading}
                />
              </Col>
              <Col span={12}>
                <Statistic
                  title="Memory Usage"
                  value={summary?.system_memory_use || '0%'}
                  loading={loading}
                />
              </Col>
            </Row>
          </Card>
        </Col>
        <Col span={12}>
          <Card title="Session Information">
            <Statistic
              title="Active Sessions"
              value={summary?.session_devices || 0}
              loading={loading}
            />
          </Card>
        </Col>
      </Row>
    </div>
  )
}
