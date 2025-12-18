import { useState } from 'react'
import { Form, Input, Button, Card, message } from 'antd'
import { UserOutlined, LockOutlined } from '@ant-design/icons'
import { useNavigate } from 'react-router-dom'
import { apiPost } from '../utils/api'
import type { LoginResponse } from '../types/api'
import { Link } from 'react-router-dom'

export default function Login() {
  const [loading, setLoading] = useState(false)
  const navigate = useNavigate()

  const handleSubmit = async (values: { username: string; password: string }) => {
    setLoading(true)
    try {
      // API interceptor returns { status: 'ok', data: {...} } format directly
      const response = await apiPost<LoginResponse>('/user/login', values)
      if (response.status === 'ok' && response.data?.token) {
        localStorage.setItem('token', response.data.token)
        localStorage.setItem('user_id', String(response.data.user_id))
        localStorage.setItem('username', response.data.username)
        if (response.data.role) {
          localStorage.setItem('role', response.data.role)
        } else {
          localStorage.setItem('role', 'user')
        }
        message.success('Login successful')
        navigate('/')
      } else {
        message.error('Login failed: Invalid response')
      }
    } catch (error: any) {
      message.error('Login failed: ' + (error.response?.data?.message || error.message || 'Unknown error'))
    } finally {
      setLoading(false)
    }
  }

  return (
    <div style={{
      display: 'flex',
      justifyContent: 'center',
      alignItems: 'center',
      minHeight: '100vh',
      background: '#f0f2f5',
    }}>
      <Card style={{ width: 400 }}>
        <h2 style={{ textAlign: 'center', marginBottom: 24 }}>Xiaozhi Admin</h2>
        <Form
          name="login"
          onFinish={handleSubmit}
          autoComplete="off"
          layout="vertical"
        >
          <Form.Item
            name="username"
            rules={[{ required: true, message: 'Please input your username!' }]}
          >
            <Input
              prefix={<UserOutlined />}
              placeholder="Username"
              size="large"
            />
          </Form.Item>

          <Form.Item
            name="password"
            rules={[{ required: true, message: 'Please input your password!' }]}
          >
            <Input.Password
              prefix={<LockOutlined />}
              placeholder="Password"
              size="large"
            />
          </Form.Item>

          <Form.Item>
            <Button
              type="primary"
              htmlType="submit"
              loading={loading}
              block
              size="large"
            >
              Login
            </Button>
          </Form.Item>

          <Form.Item style={{ marginBottom: 0, textAlign: 'center' }}>
            <Link to="/register">Don't have an account? Register</Link>
          </Form.Item>
        </Form>
      </Card>
    </div>
  )
}

