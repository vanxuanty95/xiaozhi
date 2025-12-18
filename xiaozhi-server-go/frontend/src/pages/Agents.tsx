import { useState, useEffect } from 'react'
import {
  Table,
  Button,
  Space,
  Modal,
  Form,
  Input,
  InputNumber,
  Select,
  message,
  Popconfirm,
  Tag,
  Checkbox,
  Divider,
  Switch,
  Tooltip,
} from 'antd'
import { PlusOutlined, EditOutlined, DeleteOutlined } from '@ant-design/icons'
import { agentService, Agent, AgentCreateRequest, MCPTool } from '../services/agentService'
import { providerService } from '../services/providerService'

const { TextArea } = Input

export default function Agents() {
  const [agents, setAgents] = useState<Agent[]>([])
  const [loading, setLoading] = useState(false)
  const [modalVisible, setModalVisible] = useState(false)
  const [editingAgent, setEditingAgent] = useState<Agent | null>(null)
  const [llmOptions, setLlmOptions] = useState<string[]>([])
  const [availableTools, setAvailableTools] = useState<MCPTool[]>([])
  const [restrictTools, setRestrictTools] = useState(false)
  const [form] = Form.useForm()
  const watchedEnabledTools = Form.useWatch('enabledTools', form) as string[] | undefined
  const selectedToolSet = new Set(watchedEnabledTools || [])

  useEffect(() => {
    loadAgents()
    loadLlmProviders()
    loadAvailableTools()
  }, [])

  const loadAgents = async () => {
    setLoading(true)
    try {
      const data = await agentService.list()
      setAgents(data)
    } catch (error: any) {
      message.error('Failed to load agents: ' + (error.message || 'Unknown error'))
    } finally {
      setLoading(false)
    }
  }

  const loadLlmProviders = async () => {
    try {
      const list = await providerService.getByType('LLM')
      setLlmOptions(list.map((p) => p.name))
    } catch (error: any) {
      message.error('Failed to load LLM providers: ' + (error.message || 'Unknown error'))
    }
  }

  const loadAvailableTools = async () => {
    try {
      const tools = await agentService.getAvailableTools()
      setAvailableTools(tools)
    } catch (error: any) {
      message.error('Failed to load available tools: ' + (error.message || 'Unknown error'))
    }
  }

  const handleCreate = () => {
    setEditingAgent(null)
    setRestrictTools(false)
    form.resetFields()
    form.setFieldsValue({ enabledTools: [] })
    setModalVisible(true)
  }

  const handleEdit = (agent: Agent) => {
    setEditingAgent(agent)
    const hasRestriction = (agent.enabledTools || []).length > 0
    setRestrictTools(hasRestriction)
    form.setFieldsValue({
      name: agent.name,
      prompt: agent.prompt,
      LLM: agent.LLM,
      language: agent.language,
      voice: agent.voice,
      voiceName: agent.voiceName,
      asrSpeed: agent.asrSpeed,
      speakSpeed: agent.speakSpeed,
      tone: agent.tone,
      enabledTools: agent.enabledTools || [],
    })
    setModalVisible(true)
  }

  const handleDelete = async (id: number) => {
    try {
      await agentService.delete(id)
      message.success('Agent deleted successfully')
      loadAgents()
    } catch (error: any) {
      message.error('Failed to delete agent: ' + (error.message || 'Unknown error'))
    }
  }

  const handleSubmit = async (values: AgentCreateRequest) => {
    try {
      // Default behavior: when not restricting, allow ALL tools (backend interprets empty list as no filter).
      const payload: AgentCreateRequest = { ...values }
      if (!restrictTools) {
        payload.enabledTools = []
      }
      if (editingAgent) {
        await agentService.update(editingAgent.id, payload)
        message.success('Agent updated successfully')
      } else {
        await agentService.create(payload)
        message.success('Agent created successfully')
      }
      setModalVisible(false)
      loadAgents()
    } catch (error: any) {
      message.error('Failed to save agent: ' + (error.message || 'Unknown error'))
    }
  }

  const columns = [
    {
      title: 'ID',
      dataIndex: 'id',
      key: 'id',
      width: 80,
    },
    {
      title: 'Name',
      dataIndex: 'name',
      key: 'name',
    },
    {
      title: 'LLM',
      dataIndex: 'LLM',
      key: 'LLM',
    },
    {
      title: 'Language',
      dataIndex: 'language',
      key: 'language',
    },
    {
      title: 'Voice',
      dataIndex: 'voiceName',
      key: 'voiceName',
    },
    {
      title: 'Devices',
      key: 'devices',
      render: (_: any, record: Agent) => (
        <Tag>{record.deviceIDs?.length || 0} devices</Tag>
      ),
    },
    {
      title: 'Created',
      dataIndex: 'createdAt',
      key: 'createdAt',
      render: (text: string) => new Date(text).toLocaleDateString(),
    },
    {
      title: 'Actions',
      key: 'actions',
      render: (_: any, record: Agent) => (
        <Space>
          <Button
            type="link"
            icon={<EditOutlined />}
            onClick={() => handleEdit(record)}
          >
            Edit
          </Button>
          <Popconfirm
            title="Are you sure you want to delete this agent?"
            onConfirm={() => handleDelete(record.id)}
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
      <div style={{ marginBottom: 16, display: 'flex', justifyContent: 'space-between' }}>
        <h1>Agents</h1>
        <Button type="primary" icon={<PlusOutlined />} onClick={handleCreate}>
          Create Agent
        </Button>
      </div>

      <Table
        columns={columns}
        dataSource={agents}
        loading={loading}
        rowKey="id"
        pagination={{ pageSize: 10 }}
      />

      <Modal
        title={editingAgent ? 'Edit Agent' : 'Create Agent'}
        open={modalVisible}
        onCancel={() => setModalVisible(false)}
        onOk={() => form.submit()}
        width={600}
      >
        <Form
          form={form}
          layout="vertical"
          onFinish={handleSubmit}
          initialValues={{
            asrSpeed: 2,
            speakSpeed: 2,
            tone: 50,
            language: 'Mandarin',
          }}
        >
          <Form.Item
            name="name"
            label="Agent Name"
            rules={[{ required: true, message: 'Please enter agent name' }]}
          >
            <Input placeholder="Enter agent name" />
          </Form.Item>

          <Form.Item
            name="prompt"
            label="Prompt"
            rules={[{ required: true, message: 'Please enter prompt' }]}
          >
            <TextArea rows={4} placeholder="Enter agent prompt" />
          </Form.Item>

          <Form.Item
            name="LLM"
            label="LLM"
            rules={[{ required: true, message: 'Please select LLM' }]}
          >
            <Select
              showSearch
              placeholder="Select LLM provider"
              options={llmOptions.map((name) => ({ label: name, value: name }))}
              allowClear
              onSearch={(val) => {
                if (val && !llmOptions.includes(val)) {
                  setLlmOptions((prev) => [...prev, val])
                }
              }}
              filterOption={(input, option) =>
                (option?.label as string)?.toLowerCase().includes(input.toLowerCase())
              }
            />
          </Form.Item>

          <Form.Item name="language" label="Language">
            <Select>
              <Select.Option value="Mandarin">Mandarin</Select.Option>
              <Select.Option value="English">English</Select.Option>
              <Select.Option value="Japanese">Japanese</Select.Option>
              <Select.Option value="Vietnamese">Vietnamese</Select.Option>
            </Select>
          </Form.Item>

          <Form.Item name="voice" label="Voice ID">
            <Input placeholder="Enter voice ID" />
          </Form.Item>

          <Form.Item name="voiceName" label="Voice Name">
            <Input placeholder="Enter voice name" />
          </Form.Item>

          <Form.Item name="asrSpeed" label="ASR Speed (1=patient, 2=normal, 3=fast)">
            <InputNumber min={1} max={3} />
          </Form.Item>

          <Form.Item name="speakSpeed" label="Speak Speed (1=slow, 2=normal, 3=fast)">
            <InputNumber min={1} max={3} />
          </Form.Item>

          <Form.Item name="tone" label="Tone (1-100, low-high)">
            <InputNumber min={1} max={100} />
          </Form.Item>

          <Divider>Tools</Divider>
          <Form.Item
            label="Restrict tools for this agent"
            tooltip="If off, the agent can use all available tools by default."
          >
            <Switch
              checked={restrictTools}
              onChange={(checked) => {
                setRestrictTools(checked)
                if (!checked) {
                  form.setFieldsValue({ enabledTools: [] })
                }
              }}
            />
          </Form.Item>

          {restrictTools ? (
            <Form.Item
              name="enabledTools"
              label="Enabled tools"
              tooltip="Only selected tools will be available to the LLM when using this agent."
            >
              <Checkbox.Group>
                <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
                  {availableTools.map((tool) => {
                    const requires = tool.requires
                    const requiresConfigured = tool.requiresConfigured !== false
                    const isBlocked = !!requires && !requiresConfigured
                    const isSelected = selectedToolSet.has(tool.name)
                    // If blocked, still allow unchecking if already selected.
                    const disabled = isBlocked && !isSelected

                    const label = (
                      <div>
                        <div style={{ fontWeight: 500 }}>{tool.name}</div>
                        <div style={{ fontSize: 12, color: '#666', marginTop: 2 }}>{tool.description}</div>
                        <div style={{ display: 'flex', gap: 8, marginTop: 4, flexWrap: 'wrap' }}>
                          <Tag color={tool.category === 'local' ? 'blue' : 'green'}>{tool.category}</Tag>
                          {requires === 'google_oauth' && (
                            <Tag color={requiresConfigured ? 'default' : 'red'}>
                              {requiresConfigured ? 'Google ready' : 'Needs Google connection'}
                            </Tag>
                          )}
                        </div>
                      </div>
                    )

                    return (
                      <Tooltip
                        key={tool.name}
                        title={
                          disabled && requires === 'google_oauth'
                            ? 'Connect Google OAuth in the User page to enable this tool.'
                            : undefined
                        }
                      >
                        <Checkbox value={tool.name} disabled={disabled}>
                          {label}
                        </Checkbox>
                      </Tooltip>
                    )
                  })}
                </div>
              </Checkbox.Group>
            </Form.Item>
          ) : (
            <div style={{ color: '#666', marginBottom: 12 }}>
              All tools are enabled by default.
            </div>
          )}
        </Form>
      </Modal>
    </div>
  )
}
