import { useState, useEffect } from 'react'
import {
  Card,
  Form,
  Input,
  InputNumber,
  Button,
  message,
  Tabs,
  Switch,
  Table,
  Space,
  Popconfirm,
  Modal,
  Divider,
  Tag,
} from 'antd'
import {
  EditOutlined,
  DeleteOutlined,
  PlusOutlined,
} from '@ant-design/icons'
import { systemConfigService } from '../services/systemConfigService'
import type {
  ApplicationConfig,
  AuthConfig,
  TransportConfig,
  WebConfig,
  LogConfig,
  RoleConfig,
  QuickReplyWord,
  LocalMCPFunction,
  ExitCommand,
  MCPTool,
} from '../services/systemConfigService'

export default function Settings() {
  const [loading, setLoading] = useState(false)
  const [activeTab, setActiveTab] = useState('application')
  const [form] = Form.useForm()

  // State for list-based configs
  const [roles, setRoles] = useState<RoleConfig[]>([])
  const [quickReplyWords, setQuickReplyWords] = useState<QuickReplyWord[]>([])
  const [mcpFunctions, setMcpFunctions] = useState<LocalMCPFunction[]>([])
  const [exitCommands, setExitCommands] = useState<ExitCommand[]>([])
  const [mcpServersConfig, setMcpServersConfig] = useState<any>({ mcpServers: {} })
  const [mcpTools, setMcpTools] = useState<MCPTool[]>([])

  // Modal states
  const [roleModalVisible, setRoleModalVisible] = useState(false)
  const [quickReplyModalVisible, setQuickReplyModalVisible] = useState(false)
  const [mcpFunctionModalVisible, setMcpFunctionModalVisible] = useState(false)
  const [exitCommandModalVisible, setExitCommandModalVisible] = useState(false)
  const [editingItem, setEditingItem] = useState<any>(null)

  useEffect(() => {
    loadSettings()
  }, [])

  const loadSettings = async () => {
    setLoading(true)
    try {
      // Load all configurations
      const [
        appConfig,
        authConfig,
        transportConfigs,
        webConfig,
        logConfig,
        rolesData,
        quickReplyData,
        mcpFunctionsData,
        exitCommandsData,
        mcpServersData,
        mcpToolsData,
      ] = await Promise.all([
        systemConfigService.getApplicationConfig(),
        systemConfigService.getAuthConfig(),
        systemConfigService.getTransportConfig(),
        systemConfigService.getWebConfig(),
        systemConfigService.getLogConfig(),
        systemConfigService.getRoleConfigs(),
        systemConfigService.getQuickReplyWords(),
        systemConfigService.getMCPFunctions(),
        systemConfigService.getExitCommands(),
        systemConfigService.getMCPServers(),
        systemConfigService.getMCPTools(),
      ])

      // Set form values
      // Convert transport config objects to JSON strings for textarea display
      const transportConfigsWithParsed = transportConfigs.map((cfg) => ({
        ...cfg,
        config: typeof cfg.config === 'string' 
          ? cfg.config 
          : JSON.stringify(cfg.config, null, 2),
      }))

      form.setFieldsValue({
        application: appConfig,
        auth: authConfig,
        transport: transportConfigsWithParsed,
        web: webConfig,
        log: logConfig,
      })

      // Set list data
      setRoles(rolesData)
      setQuickReplyWords(quickReplyData)
      setMcpFunctions(mcpFunctionsData)
      setExitCommands(exitCommandsData)
      
      // Initialize MCP servers config with trusted RSS URLs
      const mcpConfig = mcpServersData || { mcpServers: {} }
      if (!mcpConfig.trustedRSSURLs) {
        mcpConfig.trustedRSSURLs = []
      }
      setMcpServersConfig(mcpConfig)
      setMcpTools(mcpToolsData || [])
    } catch (error: any) {
      if (error.response?.status === 403 || error.response?.status === 401) {
        message.warning('Admin access required for settings')
      } else {
        message.error('Failed to load settings: ' + (error.message || 'Unknown error'))
      }
    } finally {
      setLoading(false)
    }
  }

  const handleSave = async (values: {
    application?: ApplicationConfig
    auth?: AuthConfig
    transport?: TransportConfig[]
    web?: WebConfig
    log?: LogConfig
  }) => {
    setLoading(true)
    try {
      const tab = activeTab

      switch (tab) {
        case 'application':
          if (values.application) {
            await systemConfigService.updateApplicationConfig(values.application)
            message.success('Application configuration saved successfully')
          }
          break
        case 'auth':
          if (values.auth) {
            await systemConfigService.updateAuthConfig(values.auth)
            message.success('Authentication configuration saved successfully')
          }
          break
        case 'transport':
          // Parse JSON strings back to objects
          if (values.transport) {
            try {
              const transportConfigs: TransportConfig[] = values.transport.map((cfg) => {
                let parsedConfig = cfg.config
                if (typeof cfg.config === 'string') {
                  try {
                    parsedConfig = JSON.parse(cfg.config)
                  } catch (e) {
                    message.error(`Invalid JSON in transport config: ${e}`)
                    throw e
                  }
                }
                return {
                  ...cfg,
                  config: parsedConfig,
                }
              })
              await systemConfigService.updateTransportConfig(transportConfigs)
              message.success('Transport configuration saved successfully')
            } catch (e: any) {
              message.error('Failed to parse transport configuration: ' + (e.message || 'Invalid JSON'))
              return
            }
          }
          break
        case 'web':
          if (values.web) {
            await systemConfigService.updateWebConfig(values.web)
            message.success('Web configuration saved successfully')
          }
          break
        case 'log':
          if (values.log) {
            await systemConfigService.updateLogConfig(values.log)
            message.success('Log configuration saved successfully')
          }
          break
        case 'mcpServers':
          // MCP servers config is handled separately
          break
        default:
          message.warning('Please select a configuration tab to save')
      }
    } catch (error: any) {
      if (error.response?.status === 403 || error.response?.status === 401) {
        message.error('Admin access required')
      } else {
        message.error('Failed to save settings: ' + (error.message || 'Unknown error'))
      }
    } finally {
      setLoading(false)
    }
  }

  // Role management
  const handleCreateRole = async (values: RoleConfig) => {
    try {
      if (editingItem) {
        await systemConfigService.updateRoleConfig(editingItem.name, values)
        message.success('Role updated successfully')
      } else {
        await systemConfigService.createRoleConfig(values)
        message.success('Role created successfully')
      }
      setRoleModalVisible(false)
      setEditingItem(null)
      await loadSettings()
    } catch (error: any) {
      message.error('Failed to save role: ' + (error.message || 'Unknown error'))
    }
  }

  const handleDeleteRole = async (name: string) => {
    try {
      await systemConfigService.deleteRoleConfig(name)
      message.success('Role deleted successfully')
      await loadSettings()
    } catch (error: any) {
      message.error('Failed to delete role: ' + (error.message || 'Unknown error'))
    }
  }

  // Quick Reply management
  const handleCreateQuickReply = async (values: QuickReplyWord) => {
    try {
      if (editingItem) {
        await systemConfigService.updateQuickReplyWord(editingItem.word, values)
        message.success('Quick reply word updated successfully')
      } else {
        await systemConfigService.createQuickReplyWord(values)
        message.success('Quick reply word created successfully')
      }
      setQuickReplyModalVisible(false)
      setEditingItem(null)
      await loadSettings()
    } catch (error: any) {
      message.error('Failed to save quick reply word: ' + (error.message || 'Unknown error'))
    }
  }

  const handleDeleteQuickReply = async (word: string) => {
    try {
      await systemConfigService.deleteQuickReplyWord(word)
      message.success('Quick reply word deleted successfully')
      await loadSettings()
    } catch (error: any) {
      message.error('Failed to delete quick reply word: ' + (error.message || 'Unknown error'))
    }
  }

  // MCP Function management
  const handleCreateMCPFunction = async (values: LocalMCPFunction) => {
    try {
      if (editingItem) {
        await systemConfigService.updateMCPFunction(editingItem.functionName, values)
        message.success('MCP function updated successfully')
      } else {
        await systemConfigService.createMCPFunction(values)
        message.success('MCP function created successfully')
      }
      setMcpFunctionModalVisible(false)
      setEditingItem(null)
      await loadSettings()
    } catch (error: any) {
      message.error('Failed to save MCP function: ' + (error.message || 'Unknown error'))
    }
  }

  const handleDeleteMCPFunction = async (functionName: string) => {
    try {
      await systemConfigService.deleteMCPFunction(functionName)
      message.success('MCP function deleted successfully')
      await loadSettings()
    } catch (error: any) {
      message.error('Failed to delete MCP function: ' + (error.message || 'Unknown error'))
    }
  }

  // Exit Command management
  const handleCreateExitCommand = async (values: ExitCommand) => {
    try {
      if (editingItem) {
        await systemConfigService.updateExitCommand(editingItem.command, values)
        message.success('Exit command updated successfully')
      } else {
        await systemConfigService.createExitCommand(values)
        message.success('Exit command created successfully')
      }
      setExitCommandModalVisible(false)
      setEditingItem(null)
      await loadSettings()
    } catch (error: any) {
      message.error('Failed to save exit command: ' + (error.message || 'Unknown error'))
    }
  }

  const handleDeleteExitCommand = async (command: string) => {
    try {
      await systemConfigService.deleteExitCommand(command)
      message.success('Exit command deleted successfully')
      await loadSettings()
    } catch (error: any) {
      message.error('Failed to delete exit command: ' + (error.message || 'Unknown error'))
    }
  }

  const roleColumns = [
    {
      title: 'Name',
      dataIndex: 'name',
      key: 'name',
    },
    {
      title: 'Description',
      dataIndex: 'description',
      key: 'description',
    },
    {
      title: 'Enabled',
      dataIndex: 'enabled',
      key: 'enabled',
      render: (enabled: boolean) => (enabled ? 'Yes' : 'No'),
    },
    {
      title: 'Actions',
      key: 'actions',
      render: (_: any, record: RoleConfig) => (
        <Space>
          <Button
            type="link"
            icon={<EditOutlined />}
            onClick={() => {
              setEditingItem(record)
              setRoleModalVisible(true)
            }}
          >
            Edit
          </Button>
          <Popconfirm
            title="Are you sure you want to delete this role?"
            onConfirm={() => handleDeleteRole(record.name)}
          >
            <Button type="link" danger icon={<DeleteOutlined />}>
              Delete
            </Button>
          </Popconfirm>
        </Space>
      ),
    },
  ]

  const quickReplyColumns = [
    {
      title: 'Word',
      dataIndex: 'word',
      key: 'word',
    },
    {
      title: 'Enabled',
      dataIndex: 'enabled',
      key: 'enabled',
      render: (enabled: boolean) => (enabled ? 'Yes' : 'No'),
    },
    {
      title: 'Actions',
      key: 'actions',
      render: (_: any, record: QuickReplyWord) => (
        <Space>
          <Button
            type="link"
            icon={<EditOutlined />}
            onClick={() => {
              setEditingItem(record)
              setQuickReplyModalVisible(true)
            }}
          >
            Edit
          </Button>
          <Popconfirm
            title="Are you sure you want to delete this quick reply word?"
            onConfirm={() => handleDeleteQuickReply(record.word)}
          >
            <Button type="link" danger icon={<DeleteOutlined />}>
              Delete
            </Button>
          </Popconfirm>
        </Space>
      ),
    },
  ]

  const mcpFunctionColumns = [
    {
      title: 'Function Name',
      dataIndex: 'functionName',
      key: 'functionName',
    },
    {
      title: 'Description',
      dataIndex: 'description',
      key: 'description',
    },
    {
      title: 'Enabled',
      dataIndex: 'enabled',
      key: 'enabled',
      render: (enabled: boolean) => (enabled ? 'Yes' : 'No'),
    },
    {
      title: 'Actions',
      key: 'actions',
      render: (_: any, record: LocalMCPFunction) => (
        <Space>
          <Button
            type="link"
            icon={<EditOutlined />}
            onClick={() => {
              setEditingItem(record)
              setMcpFunctionModalVisible(true)
            }}
          >
            Edit
          </Button>
          <Popconfirm
            title="Are you sure you want to delete this MCP function?"
            onConfirm={() => handleDeleteMCPFunction(record.functionName)}
          >
            <Button type="link" danger icon={<DeleteOutlined />}>
              Delete
            </Button>
          </Popconfirm>
        </Space>
      ),
    },
  ]

  const exitCommandColumns = [
    {
      title: 'Command',
      dataIndex: 'command',
      key: 'command',
    },
    {
      title: 'Enabled',
      dataIndex: 'enabled',
      key: 'enabled',
      render: (enabled: boolean) => (enabled ? 'Yes' : 'No'),
    },
    {
      title: 'Actions',
      key: 'actions',
      render: (_: any, record: ExitCommand) => (
        <Space>
          <Button
            type="link"
            icon={<EditOutlined />}
            onClick={() => {
              setEditingItem(record)
              setExitCommandModalVisible(true)
            }}
          >
            Edit
          </Button>
          <Popconfirm
            title="Are you sure you want to delete this exit command?"
            onConfirm={() => handleDeleteExitCommand(record.command)}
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
      <h1>System Settings</h1>
      <Card>
        <Form form={form} layout="vertical" onFinish={handleSave}>
          <Tabs
            activeKey={activeTab}
            onChange={setActiveTab}
            items={[
              // Application Configuration
              {
                key: 'application',
                label: 'Application',
                children: (
                  <>
                    <Form.Item name={['application', 'enableMCPFilter']} label="Enable MCP Filter" valuePropName="checked">
                      <Switch />
                    </Form.Item>
                    <Form.Item name={['application', 'quickReply']} label="Quick Reply" valuePropName="checked">
                      <Switch />
                    </Form.Item>
                    <Form.Item name={['application', 'saveTtsAudio']} label="Save TTS Audio" valuePropName="checked">
                      <Switch />
                    </Form.Item>
                    <Form.Item name={['application', 'saveUserAudio']} label="Save User Audio" valuePropName="checked">
                      <Switch />
                    </Form.Item>
                    <Form.Item name={['application', 'saveConversationWithAudio']} label="Save Conversation With Audio" valuePropName="checked">
                      <Switch />
                    </Form.Item>
                    <Form.Item name={['application', 'conversationAudioDir']} label="Conversation Audio Directory">
                      <Input placeholder="/path/to/audio" />
                    </Form.Item>
                    <Form.Item>
                      <Button type="primary" htmlType="submit" loading={loading}>
                        Save Application Settings
                      </Button>
                    </Form.Item>
                  </>
                ),
              },
              // Auth Configuration
              {
                key: 'auth',
                label: 'Authentication',
                children: (
                  <>
                    <Form.Item name={['auth', 'token']} label="Token">
                      <Input.Password placeholder="Server token" />
                    </Form.Item>
                    <Form.Item name={['auth', 'expiry']} label="Token Expiry (seconds)">
                      <InputNumber min={0} style={{ width: '100%' }} />
                    </Form.Item>
                    <Form.Item>
                      <Button type="primary" htmlType="submit" loading={loading}>
                        Save Auth Settings
                      </Button>
                    </Form.Item>
                  </>
                ),
              },
              // Transport Configuration
              {
                key: 'transport',
                label: 'Transport',
                children: (
                  <>
                    <Form.List name="transport">
                      {(fields) => (
                        <>
                          {fields.map((field, index) => (
                            <Card key={field.key} style={{ marginBottom: 16 }} title={`Transport ${index + 1}`}>
                              <Form.Item name={[field.name, 'type']} label="Type">
                                <Input disabled />
                              </Form.Item>
                              <Form.Item name={[field.name, 'enabled']} label="Enabled" valuePropName="checked">
                                <Switch />
                              </Form.Item>
                              <Form.Item name={[field.name, 'config']} label="Configuration (JSON)">
                                <Input.TextArea rows={6} placeholder='{"key": "value"}' />
                              </Form.Item>
                            </Card>
                          ))}
                        </>
                      )}
                    </Form.List>
                    <Form.Item>
                      <Button type="primary" htmlType="submit" loading={loading}>
                        Save Transport Settings
                      </Button>
                    </Form.Item>
                  </>
                ),
              },
              // Web Configuration
              {
                key: 'web',
                label: 'Web',
                children: (
                  <>
                    <Form.Item name={['web', 'port']} label="Port">
                      <InputNumber min={1} max={65535} style={{ width: '100%' }} />
                    </Form.Item>
                    <Form.Item name={['web', 'staticDir']} label="Static Directory">
                      <Input placeholder="/path/to/static" />
                    </Form.Item>
                    <Form.Item name={['web', 'websocket']} label="WebSocket URL">
                      <Input placeholder="ws://localhost:8000" />
                    </Form.Item>
                    <Form.Item name={['web', 'visionUrl']} label="Vision URL">
                      <Input placeholder="http://localhost:8080/api/vision" />
                    </Form.Item>
                    <Form.Item name={['web', 'activateText']} label="Activate Text">
                      <Input placeholder="Enter activation text" />
                    </Form.Item>
                    <Form.Item>
                      <Button type="primary" htmlType="submit" loading={loading}>
                        Save Web Settings
                      </Button>
                    </Form.Item>
                  </>
                ),
              },
              // Log Configuration
              {
                key: 'log',
                label: 'Log',
                children: (
                  <>
                    <Form.Item name={['log', 'logLevel']} label="Log Level">
                      <Input placeholder="debug, info, warn, error" />
                    </Form.Item>
                    <Form.Item name={['log', 'logDir']} label="Log Directory">
                      <Input placeholder="/path/to/logs" />
                    </Form.Item>
                    <Form.Item name={['log', 'logFile']} label="Log File">
                      <Input placeholder="server.log" />
                    </Form.Item>
                    <Form.Item>
                      <Button type="primary" htmlType="submit" loading={loading}>
                        Save Log Settings
                      </Button>
                    </Form.Item>
                  </>
                ),
              },
              // Roles
              {
                key: 'roles',
                label: 'Roles',
                children: (
                  <>
                    <Button
                      type="primary"
                      icon={<PlusOutlined />}
                      onClick={() => {
                        setEditingItem(null)
                        setRoleModalVisible(true)
                      }}
                      style={{ marginBottom: 16 }}
                    >
                      Add Role
                    </Button>
                    <Table
                      columns={roleColumns}
                      dataSource={roles}
                      rowKey="name"
                      pagination={false}
                    />
                  </>
                ),
              },
              // Quick Reply Words
              {
                key: 'quickReply',
                label: 'Quick Reply',
                children: (
                  <>
                    <Button
                      type="primary"
                      icon={<PlusOutlined />}
                      onClick={() => {
                        setEditingItem(null)
                        setQuickReplyModalVisible(true)
                      }}
                      style={{ marginBottom: 16 }}
                    >
                      Add Quick Reply Word
                    </Button>
                    <Table
                      columns={quickReplyColumns}
                      dataSource={quickReplyWords}
                      rowKey="word"
                      pagination={false}
                    />
                  </>
                ),
              },
              // MCP Functions
              {
                key: 'mcpFunctions',
                label: 'MCP Functions',
                children: (
                  <>
                    <Button
                      type="primary"
                      icon={<PlusOutlined />}
                      onClick={() => {
                        setEditingItem(null)
                        setMcpFunctionModalVisible(true)
                      }}
                      style={{ marginBottom: 16 }}
                    >
                      Add MCP Function
                    </Button>
                    <Table
                      columns={mcpFunctionColumns}
                      dataSource={mcpFunctions}
                      rowKey="functionName"
                      pagination={false}
                    />
                  </>
                ),
              },
              // Exit Commands
              {
                key: 'exitCommands',
                label: 'Exit Commands',
                children: (
                  <>
                    <Button
                      type="primary"
                      icon={<PlusOutlined />}
                      onClick={() => {
                        setEditingItem(null)
                        setExitCommandModalVisible(true)
                      }}
                      style={{ marginBottom: 16 }}
                    >
                      Add Exit Command
                    </Button>
                    <Table
                      columns={exitCommandColumns}
                      dataSource={exitCommands}
                      rowKey="command"
                      pagination={false}
                    />
                  </>
                ),
              },
              // MCP Servers
              {
                key: 'mcpServers',
                label: 'MCP Servers',
                children: (
                  <>
                    <div style={{ marginBottom: 16 }}>
                      <p>
                        Configure external MCP servers. For Kubernetes/Docker deployments, prefer network mode via an MCP SSE proxy
                        using <code>server_address</code>/<code>server_port</code> (or <code>url</code>).
                      </p>
                      <p style={{ color: '#666', fontSize: 12 }}>
                        Note: <code>command</code> (stdio mode) requires the executable to exist in the server container.
                      </p>
                    </div>
                    <Form.Item
                      label="MCP Server Configuration (JSON)"
                      tooltip="Configure MCP servers in JSON format. Example (network mode): { 'mcpServers': { 'xiaozhi-extensions': { 'enabled': true, 'server_address': 'xiaozhi-mcp-server-sse-proxy', 'server_port': 8081 } } }"
                    >
                      <Input.TextArea
                        rows={12}
                        value={JSON.stringify(mcpServersConfig, null, 2)}
                        onChange={(e) => {
                          try {
                            const parsed = JSON.parse(e.target.value)
                            setMcpServersConfig(parsed)
                          } catch (err) {
                            // Invalid JSON, but allow editing
                          }
                        }}
                        placeholder='{"mcpServers": {"xiaozhi-extensions": {"enabled": true, "server_address": "xiaozhi-mcp-server-sse-proxy", "server_port": 8081}}}'
                      />
                    </Form.Item>
                    <Divider>Trusted RSS URLs</Divider>
                    <div style={{ marginBottom: 16 }}>
                      <p>Configure trusted RSS feed URLs. Only URLs in this list will be allowed when the LLM requests RSS feeds.</p>
                      <p style={{ color: '#666', fontSize: 12 }}>
                        You can specify exact URLs, domains (e.g., https://feeds.bbci.co.uk), or URL prefixes. One per line or comma-separated.
                      </p>
                    </div>
                    <Form.Item
                      label="Trusted RSS URLs"
                      tooltip="List of trusted RSS feed URLs. The LLM can only use URLs from this list. Format: one per line or comma-separated"
                    >
                      <Input.TextArea
                        rows={6}
                        value={Array.isArray(mcpServersConfig.trustedRSSURLs) ? mcpServersConfig.trustedRSSURLs.join('\n') : ''}
                        onChange={(e) => {
                          const lines = e.target.value.split('\n').map(line => line.trim()).filter(line => line !== '')
                          setMcpServersConfig({
                            ...mcpServersConfig,
                            trustedRSSURLs: lines
                          })
                        }}
                        placeholder="https://feeds.bbci.co.uk/news/rss.xml&#10;https://rss.cnn.com/rss/edition.rss&#10;https://feeds.reuters.com/reuters/topNews"
                      />
                    </Form.Item>
                    <Button
                      type="primary"
                      onClick={async () => {
                        try {
                          // Ensure trustedRSSURLs is an array
                          const configToSave = {
                            ...mcpServersConfig,
                            trustedRSSURLs: Array.isArray(mcpServersConfig.trustedRSSURLs) 
                              ? mcpServersConfig.trustedRSSURLs 
                              : (mcpServersConfig.trustedRSSURLs 
                                  ? String(mcpServersConfig.trustedRSSURLs).split(',').map((url: string) => url.trim()).filter((url: string) => url)
                                  : [])
                          }
                          await systemConfigService.updateMCPServers(configToSave)
                          message.success('MCP server configuration saved successfully')
                          await loadSettings()
                        } catch (error: any) {
                          message.error('Failed to save MCP server configuration: ' + (error.message || 'Invalid JSON'))
                        }
                      }}
                    >
                      Save MCP Server Configuration
                    </Button>
                    <Divider>Available MCP Tools</Divider>
                    <Table
                      columns={[
                        {
                          title: 'Tool Name',
                          dataIndex: 'name',
                          key: 'name',
                        },
                        {
                          title: 'Description',
                          dataIndex: 'description',
                          key: 'description',
                        },
                        {
                          title: 'Category',
                          dataIndex: 'category',
                          key: 'category',
                          render: (category: string) => (
                            <Tag color={category === 'local' ? 'blue' : 'green'}>{category}</Tag>
                          ),
                        },
                      ]}
                      dataSource={mcpTools}
                      rowKey="name"
                      pagination={false}
                    />
                  </>
                ),
              },
            ]}
          />
        </Form>
      </Card>

      {/* Role Modal */}
      <Modal
        title={editingItem ? 'Edit Role' : 'Create Role'}
        open={roleModalVisible}
        onCancel={() => {
          setRoleModalVisible(false)
          setEditingItem(null)
        }}
        footer={null}
      >
        <Form
          initialValues={editingItem}
          onFinish={handleCreateRole}
          layout="vertical"
        >
          <Form.Item
            name="name"
            label="Name"
            rules={[{ required: true, message: 'Please enter role name' }]}
          >
            <Input disabled={!!editingItem} />
          </Form.Item>
          <Form.Item
            name="description"
            label="Description"
            rules={[{ required: true, message: 'Please enter description' }]}
          >
            <Input.TextArea />
          </Form.Item>
          <Form.Item name="enabled" label="Enabled" valuePropName="checked">
            <Switch />
          </Form.Item>
          <Form.Item>
            <Button type="primary" htmlType="submit">
              {editingItem ? 'Update' : 'Create'}
            </Button>
          </Form.Item>
        </Form>
      </Modal>

      {/* Quick Reply Modal */}
      <Modal
        title={editingItem ? 'Edit Quick Reply Word' : 'Create Quick Reply Word'}
        open={quickReplyModalVisible}
        onCancel={() => {
          setQuickReplyModalVisible(false)
          setEditingItem(null)
        }}
        footer={null}
      >
        <Form
          initialValues={editingItem}
          onFinish={handleCreateQuickReply}
          layout="vertical"
        >
          <Form.Item
            name="word"
            label="Word"
            rules={[{ required: true, message: 'Please enter word' }]}
          >
            <Input disabled={!!editingItem} />
          </Form.Item>
          <Form.Item name="enabled" label="Enabled" valuePropName="checked">
            <Switch />
          </Form.Item>
          <Form.Item>
            <Button type="primary" htmlType="submit">
              {editingItem ? 'Update' : 'Create'}
            </Button>
          </Form.Item>
        </Form>
      </Modal>

      {/* MCP Function Modal */}
      <Modal
        title={editingItem ? 'Edit MCP Function' : 'Create MCP Function'}
        open={mcpFunctionModalVisible}
        onCancel={() => {
          setMcpFunctionModalVisible(false)
          setEditingItem(null)
        }}
        footer={null}
      >
        <Form
          initialValues={editingItem}
          onFinish={handleCreateMCPFunction}
          layout="vertical"
        >
          <Form.Item
            name="functionName"
            label="Function Name"
            rules={[{ required: true, message: 'Please enter function name' }]}
          >
            <Input disabled={!!editingItem} />
          </Form.Item>
          <Form.Item
            name="description"
            label="Description"
            rules={[{ required: true, message: 'Please enter description' }]}
          >
            <Input.TextArea />
          </Form.Item>
          <Form.Item name="enabled" label="Enabled" valuePropName="checked">
            <Switch />
          </Form.Item>
          <Form.Item>
            <Button type="primary" htmlType="submit">
              {editingItem ? 'Update' : 'Create'}
            </Button>
          </Form.Item>
        </Form>
      </Modal>

      {/* Exit Command Modal */}
      <Modal
        title={editingItem ? 'Edit Exit Command' : 'Create Exit Command'}
        open={exitCommandModalVisible}
        onCancel={() => {
          setExitCommandModalVisible(false)
          setEditingItem(null)
        }}
        footer={null}
      >
        <Form
          initialValues={editingItem}
          onFinish={handleCreateExitCommand}
          layout="vertical"
        >
          <Form.Item
            name="command"
            label="Command"
            rules={[{ required: true, message: 'Please enter command' }]}
          >
            <Input disabled={!!editingItem} />
          </Form.Item>
          <Form.Item name="enabled" label="Enabled" valuePropName="checked">
            <Switch />
          </Form.Item>
          <Form.Item>
            <Button type="primary" htmlType="submit">
              {editingItem ? 'Update' : 'Create'}
            </Button>
          </Form.Item>
        </Form>
      </Modal>
    </div>
  )
}
