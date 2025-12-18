import { useState, useEffect } from 'react'
import {
  Table,
  Button,
  Space,
  Tag,
  message,
  Popconfirm,
  Modal,
  Form,
  Input,
  InputNumber,
  Select,
  Switch,
  Drawer,
  List,
  Card,
  Typography,
} from 'antd'
import { DeleteOutlined, EditOutlined, PlusOutlined, SoundOutlined, PlayCircleOutlined, PauseCircleOutlined } from '@ant-design/icons'
import { deviceService, Device, DeviceBindRequest, Conversation, ConversationData } from '../services/deviceService'
import { agentService, Agent } from '../services/agentService'

const { Text, Paragraph } = Typography

export default function Devices() {
  const [devices, setDevices] = useState<Device[]>([])
  const [loading, setLoading] = useState(false)
  const [modalVisible, setModalVisible] = useState(false)
  const [bindModalVisible, setBindModalVisible] = useState(false)
  const [editingDevice, setEditingDevice] = useState<Device | null>(null)
  const [agents, setAgents] = useState<Agent[]>([])
  const [form] = Form.useForm()
  const [bindForm] = Form.useForm()
  const [conversationsDrawerVisible, setConversationsDrawerVisible] = useState(false)
  const [conversations, setConversations] = useState<Conversation[]>([])
  const [loadingConversations, setLoadingConversations] = useState(false)
  const [playingAudio, setPlayingAudio] = useState<string | null>(null)
  const [audioElements] = useState<Map<string, HTMLAudioElement>>(new Map())

  useEffect(() => {
    loadDevices()
    loadAgents()
  }, [])

  const loadDevices = async () => {
    setLoading(true)
    try {
      const data = await deviceService.list()
      setDevices(data)
    } catch (error: any) {
      message.error('Failed to load devices: ' + (error.message || 'Unknown error'))
    } finally {
      setLoading(false)
    }
  }

  const loadAgents = async () => {
    try {
      const data = await agentService.list()
      setAgents(data)
    } catch (error: any) {
      message.error('Failed to load agents: ' + (error.message || 'Unknown error'))
    }
  }

  const handleEdit = (device: Device) => {
    setEditingDevice(device)
    form.setFieldsValue({
      name: device.name,
      authStatus: device.authStatus,
      agent_id: device.agentID, // Use agent_id to match API field name
      online: device.online,
    })
    setModalVisible(true)
  }

  const handleDelete = async (deviceID: string) => {
    try {
      await deviceService.delete(deviceID)
      message.success('Device deleted successfully')
      loadDevices()
    } catch (error: any) {
      message.error('Failed to delete device: ' + (error.message || 'Unknown error'))
    }
  }

  const handleSubmit = async (values: any) => {
    if (!editingDevice) return

    try {
      // Prepare update data with correct field names
      const updateData: any = {}
      if (values.name !== undefined) updateData.name = values.name
      if (values.authStatus !== undefined) updateData.authStatus = values.authStatus
      if (values.online !== undefined) updateData.online = values.online
      if (values.agent_id !== undefined) updateData.agent_id = values.agent_id

      await deviceService.update(editingDevice.deviceId, updateData)
      message.success('Device updated successfully')
      setModalVisible(false)
      loadDevices()
    } catch (error: any) {
      message.error('Failed to update device: ' + (error.message || 'Unknown error'))
    }
  }

  const handleBindSubmit = async (values: DeviceBindRequest) => {
    try {
      // Only include agentID if it's provided
      const bindData: DeviceBindRequest = {
        authCode: values.authCode,
      }
      if (values.agentID) {
        bindData.agentID = values.agentID
      }
      await deviceService.bind(bindData)
      message.success('Device bound successfully')
      setBindModalVisible(false)
      bindForm.resetFields()
      loadDevices()
    } catch (error: any) {
      message.error('Failed to bind device: ' + (error.message || 'Unknown error'))
    }
  }

  const handleOpenBindModal = () => {
    setBindModalVisible(true)
    bindForm.resetFields()
  }

  const handleViewConversations = async (deviceId: string) => {
    setConversationsDrawerVisible(true)
    setLoadingConversations(true)
    try {
      const data = await deviceService.getConversations(deviceId)
      setConversations(data)
    } catch (error: any) {
      message.error('Failed to load conversations: ' + (error.message || 'Unknown error'))
    } finally {
      setLoadingConversations(false)
    }
  }

  const handlePlayAudio = async (audioPath: string) => {
    if (!audioPath) {
      message.error('No audio file path provided')
      return
    }

    // Stop currently playing audio
    if (playingAudio) {
      const currentAudio = audioElements.get(playingAudio)
      if (currentAudio) {
        currentAudio.pause()
        currentAudio.currentTime = 0
      }
    }

    // If already playing this audio, just pause it
    if (playingAudio === audioPath) {
      const audio = audioElements.get(audioPath)
      if (audio) {
        audio.pause()
        setPlayingAudio(null)
      }
      return
    }

    // Create audio element if it doesn't exist
    if (!audioElements.has(audioPath)) {
      try {
        // Construct full URL - audio files are served from the backend
        // Remove any leading path separators and construct URL
        const cleanPath = audioPath.replace(/^\/+/, '')
        const audioUrl = `/api/user/conversations/${cleanPath}`
        
        // Fetch audio file with authentication headers
        // Use fetch directly to get blob response with proper auth headers
        const token = localStorage.getItem('token')
        const response = await fetch(audioUrl, {
          headers: {
            'Authorization': token ? `Bearer ${token}` : '',
          },
        })

        if (!response.ok) {
          if (response.status === 401) {
            message.error('Authentication required. Please login again.')
            localStorage.removeItem('token')
            window.location.href = '/login'
            return
          }
          throw new Error(`Failed to fetch audio: ${response.statusText}`)
        }

        // Convert response to blob
        const blob = await response.blob()
        
        // Create object URL from blob
        const objectUrl = URL.createObjectURL(blob)
        
        // Create audio element with object URL
        const audio = new Audio(objectUrl)
        audioElements.set(audioPath, audio)
        
        // Clean up object URL when audio is done
        audio.onended = () => {
          setPlayingAudio(null)
          // Clean up object URL after a delay to allow for replay
          setTimeout(() => {
            URL.revokeObjectURL(objectUrl)
          }, 1000)
        }

        audio.onerror = (e) => {
          message.error(`Failed to load audio file`)
          setPlayingAudio(null)
          URL.revokeObjectURL(objectUrl)
          console.error('Audio load error:', e)
        }
      } catch (error: any) {
        message.error('Failed to load audio: ' + (error.message || 'Unknown error'))
        setPlayingAudio(null)
        return
      }
    }

    // Play audio
    const audio = audioElements.get(audioPath)!
    audio.play().catch((err) => {
      message.error('Failed to play audio: ' + err.message)
      setPlayingAudio(null)
    })
    setPlayingAudio(audioPath)
  }

  const parseConversationData = (dialogStr?: string): ConversationData | null => {
    if (!dialogStr) return null
    try {
      return JSON.parse(dialogStr) as ConversationData
    } catch {
      return null
    }
  }

  const columns = [
    {
      title: 'Device ID',
      dataIndex: 'deviceId',
      key: 'deviceId',
    },
    {
      title: 'Name',
      dataIndex: 'name',
      key: 'name',
    },
    {
      title: 'Status',
      key: 'status',
      render: (_: any, record: Device) => (
        <Space>
          {record.online ? (
            <Tag color="green">Online</Tag>
          ) : (
            <Tag color="default">Offline</Tag>
          )}
          {record.authStatus && (
            <Tag color={record.authStatus === 'pending' ? 'orange' : 'blue'}>
              {record.authStatus}
            </Tag>
          )}
        </Space>
      ),
    },
    {
      title: 'Version',
      dataIndex: 'version',
      key: 'version',
    },
    {
      title: 'Board Type',
      dataIndex: 'boardType',
      key: 'boardType',
    },
    {
      title: 'Last Active',
      dataIndex: 'lastActiveTimeV2',
      key: 'lastActiveTimeV2',
      render: (text: string) => (text ? new Date(text).toLocaleString() : '-'),
    },
    {
      title: 'Actions',
      key: 'actions',
      render: (_: any, record: Device) => (
        <Space>
          <Button
            type="link"
            icon={<EditOutlined />}
            onClick={() => handleEdit(record)}
          >
            Edit
          </Button>
          <Button
            type="link"
            icon={<SoundOutlined />}
            onClick={() => handleViewConversations(record.deviceId)}
          >
            Conversations
          </Button>
          <Popconfirm
            title="Are you sure you want to delete this device?"
            onConfirm={() => handleDelete(record.deviceId)}
            okText="Yes"
            cancelText="No"
          >
            <Button type="link" danger icon={<DeleteOutlined />}>
              Delete
            </Button>
          </Popconfirm>
        </Space>
      ),
    },
  ]

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 16 }}>
        <h1 style={{ margin: 0 }}>Devices</h1>
        <Button
          type="primary"
          icon={<PlusOutlined />}
          onClick={handleOpenBindModal}
        >
          Bind Device
        </Button>
      </div>

      <Table
        columns={columns}
        dataSource={devices}
        loading={loading}
        rowKey="deviceId"
        pagination={{ pageSize: 10 }}
      />

      <Modal
        title="Edit Device"
        open={modalVisible}
        onCancel={() => setModalVisible(false)}
        onOk={() => form.submit()}
      >
        <Form form={form} layout="vertical" onFinish={handleSubmit}>
          <Form.Item name="name" label="Device Name">
            <Input placeholder="Enter device name" />
          </Form.Item>

          <Form.Item name="authStatus" label="Auth Status">
            <Select>
              <Select.Option value="pending">Pending</Select.Option>
              <Select.Option value="approved">Approved</Select.Option>
              <Select.Option value="rejected">Rejected</Select.Option>
            </Select>
          </Form.Item>

          <Form.Item name="online" label="Online Status" valuePropName="checked">
            <Switch checkedChildren="Online" unCheckedChildren="Offline" />
          </Form.Item>

          <Form.Item name="agent_id" label="Agent">
            <Select placeholder="Select an agent" allowClear>
              {agents.map((agent) => (
                <Select.Option key={agent.id} value={agent.id}>
                  {agent.name}
                </Select.Option>
              ))}
            </Select>
          </Form.Item>
        </Form>
      </Modal>

      <Modal
        title="Bind Device"
        open={bindModalVisible}
        onCancel={() => {
          setBindModalVisible(false)
          bindForm.resetFields()
        }}
        onOk={() => bindForm.submit()}
        okText="Bind"
      >
        <Form form={bindForm} layout="vertical" onFinish={handleBindSubmit}>
          <Form.Item
            name="authCode"
            label="Authentication Code"
            rules={[
              { required: true, message: 'Please enter the authentication code' },
              {
                validator: (_: any, value: number) => {
                  if (!value) {
                    return Promise.resolve()
                  }
                  const numValue = typeof value === 'string' ? parseInt(value, 10) : value
                  if (isNaN(numValue)) {
                    return Promise.reject(new Error('Authentication code must be a number'))
                  }
                  if (numValue < 100000 || numValue > 999999) {
                    return Promise.reject(new Error('Authentication code must be 6 digits (100000-999999)'))
                  }
                  return Promise.resolve()
                },
              },
            ]}
          >
            <InputNumber
              placeholder="Enter 6-digit code from device"
              min={100000}
              max={999999}
              style={{ width: '100%' }}
              controls={false}
            />
          </Form.Item>

          <Form.Item
            name="agentID"
            label="Agent (Optional)"
            tooltip="You can assign an agent later by editing the device"
          >
            <Select placeholder="Select an agent (optional)">
              {agents.map((agent) => (
                <Select.Option key={agent.id} value={agent.id}>
                  {agent.name}
                </Select.Option>
              ))}
            </Select>
          </Form.Item>
        </Form>
      </Modal>

      <Drawer
        title="Device Conversations"
        placement="right"
        width={600}
        open={conversationsDrawerVisible}
        onClose={() => {
          setConversationsDrawerVisible(false)
          // Stop all audio when closing
          if (playingAudio) {
            const audio = audioElements.get(playingAudio)
            if (audio) {
              audio.pause()
              audio.currentTime = 0
            }
            setPlayingAudio(null)
          }
        }}
      >
        <List
          loading={loadingConversations}
          dataSource={conversations}
          renderItem={(conversation) => {
            const convData = parseConversationData(conversation.dialog)
            const messages = convData?.dialog || []

            return (
              <Card
                key={conversation.id}
                style={{ marginBottom: 16 }}
                title={
                  <Space>
                    <Text strong>Conversation {conversation.id}</Text>
                    <Tag>{new Date(conversation.createdAt).toLocaleString()}</Tag>
                  </Space>
                }
              >
                <div style={{ marginBottom: 16 }}>
                  <Text strong>Messages:</Text>
                  <List
                    size="small"
                    dataSource={messages}
                    renderItem={(msg: any, idx: number) => {
                      const hasAudio = msg.audio_file && msg.audio_file !== ''
                      const isPlaying = playingAudio === msg.audio_file
                      return (
                        <List.Item
                          key={`${msg.role}-${idx}-${msg.content}`}
                          actions={
                            hasAudio
                              ? [
                                  <Button
                                    type="text"
                                    size="small"
                                    icon={isPlaying ? <PauseCircleOutlined /> : <PlayCircleOutlined />}
                                    onClick={() => handlePlayAudio(msg.audio_file)}
                                  >
                                    {isPlaying ? 'Pause' : 'Play'}
                                  </Button>,
                                ]
                              : undefined
                          }
                        >
                          <Space direction="vertical" style={{ width: '100%' }}>
                            <Space>
                              <Tag color={msg.role === 'user' ? 'blue' : 'green'}>{msg.role}</Tag>
                              {hasAudio && <Tag color="orange">Audio</Tag>}
                            </Space>
                            <Paragraph style={{ margin: 0 }}>
                              {msg.content || '(No content)'}
                            </Paragraph>
                          </Space>
                        </List.Item>
                      )
                    }}
                  />
                </div>
              </Card>
            )
          }}
        />
      </Drawer>
    </div>
  )
}
