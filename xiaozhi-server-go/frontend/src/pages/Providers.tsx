import { useEffect, useMemo, useState, useCallback, useRef } from 'react'
import { Card, Tabs, Table, Button, Space, Modal, Form, Input, message, Popconfirm, Tag } from 'antd'
import { useNavigate } from 'react-router-dom'
import type { ProviderType, ProviderItem } from '../services/providerService'
import { providerService } from '../services/providerService'
import { useI18n } from '../i18n'

type ProviderRecord = ProviderItem & { key: string }

const providerTypes: { key: ProviderType; label: string }[] = [
  { key: 'LLM', label: 'LLM' },
  { key: 'ASR', label: 'ASR' },
  { key: 'TTS', label: 'TTS' },
  { key: 'VLLLM', label: 'VLLLM' },
]

export default function Providers() {
  const { t } = useI18n()
  const navigate = useNavigate()
  const userRole = localStorage.getItem('role') || 'user'
  const [activeType, setActiveType] = useState<ProviderType>('LLM')
  const activeTypeRef = useRef<ProviderType>(activeType)
  const [loading, setLoading] = useState(false)
  const [data, setData] = useState<ProviderRecord[]>([])
  const [modalVisible, setModalVisible] = useState(false)
  const [editing, setEditing] = useState<ProviderRecord | null>(null)
  const [form] = Form.useForm()

  // Redirect non-admin users
  useEffect(() => {
    if (userRole !== 'admin') {
      message.error('Access denied. Admin only.')
      navigate('/')
    }
  }, [userRole, navigate])

  // Keep ref in sync with state
  useEffect(() => {
    activeTypeRef.current = activeType
  }, [activeType])

  const columns = useMemo(
    () => [
      { title: t('name'), dataIndex: 'name', key: 'name' },
      { title: t('type'), dataIndex: 'type', key: 'type' },
      {
        title: t('data'),
        dataIndex: 'data',
        key: 'data',
        ellipsis: true,
        render: (val: any) => {
          try {
            return JSON.stringify(val)
          } catch {
            return String(val)
          }
        },
      },
      {
        title: 'Raw',
        dataIndex: 'raw',
        key: 'raw',
        ellipsis: true,
        render: (val?: string) => (val ? <Tag color="blue">raw</Tag> : null),
      },
      {
        title: t('edit'),
        key: 'actions',
        render: (_: any, record: ProviderRecord) => (
          <Space>
            <Button type="link" onClick={() => handleEdit(record)}>
              {t('edit')}
            </Button>
            <Popconfirm
              title={t('delete')}
              onConfirm={() => handleDelete(record)}
              okText={t('delete')}
            >
              <Button type="link" danger>
                {t('delete')}
              </Button>
            </Popconfirm>
          </Space>
        ),
      },
    ],
    [t],
  )

  const loadData = useCallback(async (type: ProviderType) => {
    setLoading(true)
    try {
      const list = await providerService.getByType(type)
      setData(
        list.map((item, idx) => ({
          ...item,
          key: `${item.name}-${idx}`,
        })),
      )
    } catch (error: any) {
      message.error(error?.response?.data?.message || error.message || 'Failed to load providers')
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    loadData(activeType)
  }, [activeType, loadData])

  const handleCreate = () => {
    setEditing(null)
    form.resetFields()
    form.setFieldsValue({ type: activeType })
    setModalVisible(true)
  }

  const handleEdit = (record: ProviderRecord) => {
    setEditing(record)
    form.setFieldsValue({
      type: record.type,
      name: record.name,
      data: record.raw ? record.raw : JSON.stringify(record.data, null, 2),
    })
    setModalVisible(true)
  }

  const handleDelete = async (record: ProviderRecord) => {
    try {
      await providerService.delete(record.type, record.name)
      message.success('Deleted')
      // Use the current activeType from ref to ensure we get the latest value
      loadData(activeTypeRef.current)
    } catch (error: any) {
      message.error(error?.response?.data?.message || error.message || 'Failed to delete')
    }
  }

  const handleSubmit = async (values: any) => {
    try {
      let parsed: any = values.data
      if (typeof values.data === 'string' && values.data.trim()) {
        parsed = JSON.parse(values.data)
      }
      if (editing) {
        await providerService.update(values.type, values.name, parsed)
        message.success('Updated')
      } else {
        await providerService.create({ type: values.type, name: values.name, data: parsed })
        message.success('Created')
      }
      setModalVisible(false)
      // Use the current activeType from ref to ensure we get the latest value
      loadData(activeTypeRef.current)
    } catch (error: any) {
      message.error(error?.response?.data?.message || error.message || 'Failed to save')
    }
  }

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 16 }}>
        <h1>{t('providers')}</h1>
        <Button type="primary" onClick={handleCreate}>
          {t('create')}
        </Button>
      </div>

      <Card>
        <Tabs
          activeKey={activeType}
          onChange={(key) => setActiveType(key as ProviderType)}
          items={providerTypes.map((p) => ({ key: p.key, label: p.label }))}
        />
        <Table
          columns={columns}
          dataSource={data}
          loading={loading}
          pagination={{ pageSize: 10 }}
          size="middle"
        />
      </Card>

      <Modal
        open={modalVisible}
        onCancel={() => setModalVisible(false)}
        onOk={() => form.submit()}
        title={editing ? t('edit') : t('create')}
        destroyOnClose
        width={640}
      >
        <Form
          form={form}
          layout="vertical"
          onFinish={handleSubmit}
          initialValues={{ type: activeType }}
        >
          <Form.Item name="type" label={t('type')} rules={[{ required: true }]}>
            <Input disabled />
          </Form.Item>

          <Form.Item name="name" label={t('name')} rules={[{ required: true }]}>
            <Input placeholder="provider-name" />
          </Form.Item>

          <Form.Item
            name="data"
            label={t('data')}
            rules={[{ required: true, message: 'Data is required' }]}
          >
            <Input.TextArea rows={8} placeholder='{"key":"value"}' />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  )
}


