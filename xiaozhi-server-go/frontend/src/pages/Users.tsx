import { useState, useEffect } from 'react'
import { Card, Descriptions, Button, Modal, Form, Input, message, Tabs, Table, Space, Popconfirm } from 'antd'
import { EditOutlined, PlusOutlined, DeleteOutlined } from '@ant-design/icons'
import { userService, UserProfile } from '../services/userService'
import { trustedContactService, TrustedContact, UpsertTrustedContactRequest } from '../services/trustedContactService'
import { gmailOAuthService, GmailOAuthStatus } from '../services/gmailOAuthService'

export default function Users() {
  const [profile, setProfile] = useState<UserProfile | null>(null)
  const [loading, setLoading] = useState(false)
  const [modalVisible, setModalVisible] = useState(false)
  const [form] = Form.useForm()

  const [contacts, setContacts] = useState<TrustedContact[]>([])
  const [contactsLoading, setContactsLoading] = useState(false)
  const [contactModalVisible, setContactModalVisible] = useState(false)
  const [contactForm] = Form.useForm()
  const [editingContact, setEditingContact] = useState<TrustedContact | null>(null)

  const [gmailStatus, setGmailStatus] = useState<GmailOAuthStatus>({ connected: false })
  const [gmailLoading, setGmailLoading] = useState(false)

  useEffect(() => {
    loadProfile()
    loadContacts()
    loadGmailStatus()

    const params = new URLSearchParams(window.location.search)
    if (params.get('google') === 'connected' || params.get('gmail') === 'connected') {
      message.success('Google connected')
      // Clean up query param
      window.history.replaceState({}, '', window.location.pathname)
    }
  }, [])

  const loadProfile = async () => {
    setLoading(true)
    try {
      const data = await userService.getProfile()
      setProfile(data)
    } catch (error: any) {
      message.error('Failed to load profile: ' + (error.message || 'Unknown error'))
    } finally {
      setLoading(false)
    }
  }

  const loadContacts = async () => {
    setContactsLoading(true)
    try {
      const data = await trustedContactService.list()
      setContacts(data || [])
    } catch (error: any) {
      message.error('Failed to load trusted contacts: ' + (error.message || 'Unknown error'))
    } finally {
      setContactsLoading(false)
    }
  }

  const loadGmailStatus = async () => {
    setGmailLoading(true)
    try {
      const s = await gmailOAuthService.getStatus()
      setGmailStatus(s || { connected: false })
    } catch (error: any) {
      // Non-fatal; show disconnected state
      setGmailStatus({ connected: false })
    } finally {
      setGmailLoading(false)
    }
  }

  const handleConnectGmail = async () => {
    try {
      const url = await gmailOAuthService.getAuthorizeUrl()
      window.location.href = url
    } catch (error: any) {
      message.error('Failed to start Gmail connection: ' + (error.message || 'Unknown error'))
    }
  }

  const handleDisconnectGmail = async () => {
    try {
      await gmailOAuthService.disconnect()
      message.success('Gmail disconnected')
      await loadGmailStatus()
    } catch (error: any) {
      message.error('Failed to disconnect Gmail: ' + (error.message || 'Unknown error'))
    }
  }

  const handleEdit = () => {
    if (profile) {
      form.setFieldsValue({
        nickname: profile.nickname,
        email: profile.email,
        head_img: profile.head_img,
      })
      setModalVisible(true)
    }
  }

  const handleSubmit = async (values: Partial<UserProfile>) => {
    try {
      await userService.updateProfile(values)
      message.success('Profile updated successfully')
      setModalVisible(false)
      loadProfile()
    } catch (error: any) {
      message.error('Failed to update profile: ' + (error.message || 'Unknown error'))
    }
  }

  const openCreateContact = () => {
    setEditingContact(null)
    contactForm.resetFields()
    setContactModalVisible(true)
  }

  const openEditContact = (c: TrustedContact) => {
    setEditingContact(c)
    contactForm.setFieldsValue({
      name: c.name,
      email: c.email,
      aliases: c.aliases,
    })
    setContactModalVisible(true)
  }

  const handleSaveContact = async (values: UpsertTrustedContactRequest) => {
    try {
      if (editingContact) {
        await trustedContactService.update(editingContact.id, values)
        message.success('Trusted contact updated')
      } else {
        await trustedContactService.create(values)
        message.success('Trusted contact created')
      }
      setContactModalVisible(false)
      setEditingContact(null)
      await loadContacts()
    } catch (error: any) {
      message.error('Failed to save trusted contact: ' + (error.message || 'Unknown error'))
    }
  }

  const handleDeleteContact = async (id: number) => {
    try {
      await trustedContactService.remove(id)
      message.success('Trusted contact deleted')
      await loadContacts()
    } catch (error: any) {
      message.error('Failed to delete trusted contact: ' + (error.message || 'Unknown error'))
    }
  }

  if (loading) {
    return <div>Loading...</div>
  }

  if (!profile) {
    return <div>No profile data</div>
  }

  return (
    <div>
      <h1>User</h1>
      <Tabs
        items={[
          {
            key: 'profile',
            label: 'Profile',
            children: (
              <>
                <div style={{ marginBottom: 16, display: 'flex', justifyContent: 'space-between' }}>
                  <div />
                  <Button type="primary" icon={<EditOutlined />} onClick={handleEdit}>
                    Edit Profile
                  </Button>
                </div>
                <Card>
                  <Descriptions column={2} bordered>
                    <Descriptions.Item label="User ID">{profile.user_id}</Descriptions.Item>
                    <Descriptions.Item label="Username">{profile.username}</Descriptions.Item>
                    <Descriptions.Item label="Nickname">{profile.nickname || '-'}</Descriptions.Item>
                    <Descriptions.Item label="Email">{profile.email || '-'}</Descriptions.Item>
                    <Descriptions.Item label="Avatar">
                      {profile.head_img ? (
                        <img src={profile.head_img} alt="Avatar" style={{ width: 50, height: 50 }} />
                      ) : (
                        '-'
                      )}
                    </Descriptions.Item>
                    <Descriptions.Item label="Created At">
                      {new Date(profile.created_at).toLocaleString()}
                    </Descriptions.Item>
                    <Descriptions.Item label="Updated At" span={2}>
                      {new Date(profile.updated_at).toLocaleString()}
                    </Descriptions.Item>
                  </Descriptions>
                </Card>
              </>
            ),
          },
          {
            key: 'trustedContacts',
            label: 'Trusted Contacts',
            children: (
              <Card>
                <div style={{ marginBottom: 16, display: 'flex', justifyContent: 'space-between' }}>
                  <div style={{ color: '#666' }}>
                    Only contacts in this list can be used for sending emails.
                  </div>
                  <Button type="primary" icon={<PlusOutlined />} onClick={openCreateContact}>
                    Add Contact
                  </Button>
                </div>
                <Table
                  loading={contactsLoading}
                  dataSource={contacts}
                  rowKey="id"
                  pagination={false}
                  columns={[
                    { title: 'Name', dataIndex: 'name', key: 'name' },
                    { title: 'Email', dataIndex: 'email', key: 'email' },
                    { title: 'Aliases', dataIndex: 'aliases', key: 'aliases' },
                    {
                      title: 'Actions',
                      key: 'actions',
                      render: (_: any, record: TrustedContact) => (
                        <Space>
                          <Button type="link" onClick={() => openEditContact(record)}>
                            Edit
                          </Button>
                          <Popconfirm
                            title="Delete this contact?"
                            onConfirm={() => handleDeleteContact(record.id)}
                          >
                            <Button type="link" danger icon={<DeleteOutlined />}>
                              Delete
                            </Button>
                          </Popconfirm>
                        </Space>
                      ),
                    },
                  ]}
                />
              </Card>
            ),
          },
          {
            key: 'gmail',
            label: 'Google',
            children: (
              <Card>
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                  <div>
                    <div style={{ fontWeight: 600 }}>Google OAuth2</div>
                    <div style={{ color: '#666', marginTop: 4 }}>
                      Required for the MCP <code>send_email</code> and <code>check_schedule</code> tools.
                    </div>
                  </div>
                  {gmailStatus.connected ? (
                    <Popconfirm title="Disconnect Google?" onConfirm={handleDisconnectGmail}>
                      <Button danger loading={gmailLoading}>
                        Disconnect
                      </Button>
                    </Popconfirm>
                  ) : (
                    <Button type="primary" onClick={handleConnectGmail} loading={gmailLoading}>
                      Connect Google
                    </Button>
                  )}
                </div>

                <div style={{ marginTop: 16 }}>
                  <div>
                    Status:{' '}
                    <b>{gmailStatus.connected ? 'Connected' : 'Not connected'}</b>
                  </div>
                  {gmailStatus.provider && (
                    <div style={{ marginTop: 4, color: '#666' }}>Provider: {gmailStatus.provider}</div>
                  )}
                </div>
              </Card>
            ),
          },
        ]}
      />

      <Modal
        title="Edit Profile"
        open={modalVisible}
        onCancel={() => setModalVisible(false)}
        onOk={() => form.submit()}
      >
        <Form form={form} layout="vertical" onFinish={handleSubmit}>
          <Form.Item name="nickname" label="Nickname">
            <Input placeholder="Enter nickname" />
          </Form.Item>

          <Form.Item name="email" label="Email">
            <Input type="email" placeholder="Enter email" />
          </Form.Item>

          <Form.Item name="head_img" label="Avatar URL">
            <Input placeholder="Enter avatar URL" />
          </Form.Item>
        </Form>
      </Modal>

      <Modal
        title={editingContact ? 'Edit Trusted Contact' : 'Add Trusted Contact'}
        open={contactModalVisible}
        onCancel={() => {
          setContactModalVisible(false)
          setEditingContact(null)
        }}
        onOk={() => contactForm.submit()}
      >
        <Form form={contactForm} layout="vertical" onFinish={handleSaveContact}>
          <Form.Item
            name="name"
            label="Name"
            rules={[{ required: true, message: 'Please enter name' }]}
          >
            <Input placeholder="Adam" />
          </Form.Item>
          <Form.Item
            name="email"
            label="Email"
            rules={[{ required: true, message: 'Please enter email' }, { type: 'email' }]}
          >
            <Input placeholder="adam@example.com" />
          </Form.Item>
          <Form.Item
            name="aliases"
            label="Aliases (comma-separated)"
          >
            <Input placeholder="Adam S., Adam (Sales)" />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  )
}
