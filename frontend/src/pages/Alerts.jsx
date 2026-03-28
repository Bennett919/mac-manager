import React, { useState, useEffect } from 'react'
import { Card, Table, Tag, Button, message, Space, Modal, Form, Input } from 'antd'
import { macAPI } from '../services/api'
import dayjs from 'dayjs'

const { TextArea } = Input

export function Alerts() {
  const [alerts, setAlerts] = useState([])
  const [loading, setLoading] = useState(true)
  const [ackModalVisible, setAckModalVisible] = useState(false)
  const [currentAlert, setCurrentAlert] = useState(null)
  const [ackForm] = Form.useForm()

  useEffect(() => {
    loadAlerts()
  }, [])

  const loadAlerts = async () => {
    try {
      const data = await macAPI.getAlerts('pending')
      setAlerts(data.alerts || [])
    } catch (error) {
      console.error('Failed to load alerts:', error)
      message.error('加载告警列表失败')
    } finally {
      setLoading(false)
    }
  }

  const handleAcknowledge = async (values) => {
    try {
      await macAPI.acknowledgeAlert(currentAlert.id, values.acknowledged_by)
      message.success('告警已确认')
      setAckModalVisible(false)
      ackForm.resetFields()
      loadAlerts()
    } catch (error) {
      message.error('确认失败：' + error.message)
    }
  }

  const getTypeTag = (type) => {
    const colorMap = {
      timeout_pending: 'warning',
      low_stock: 'error',
      recycle_pending: 'default'
    }
    const textMap = {
      timeout_pending: '超期待回收',
      low_stock: '库存不足',
      recycle_pending: '待回收确认'
    }
    return <Tag color={colorMap[type]}>{textMap[type] || type}</Tag>
  }

  const columns = [
    {
      title: '告警 ID',
      dataIndex: 'id',
      key: 'id',
      width: 80
    },
    {
      title: '类型',
      dataIndex: 'alert_type',
      key: 'alert_type',
      width: 120,
      render: (type) => getTypeTag(type)
    },
    {
      title: '消息',
      dataIndex: 'message',
      key: 'message',
      ellipsis: true
    },
    {
      title: '创建时间',
      dataIndex: 'created_at',
      key: 'created_at',
      width: 180,
      render: (time) => dayjs(time).format('YYYY-MM-DD HH:mm:ss')
    },
    {
      title: '操作',
      key: 'action',
      width: 120,
      render: (_, record) => (
        <Button
          size="small"
          type="primary"
          onClick={() => {
            setCurrentAlert(record)
            setAckModalVisible(true)
          }}
        >
          确认
        </Button>
      )
    }
  ]

  return (
    <div>
      <div className="card">
        <div className="card-title">待处理告警</div>
        <Table
          columns={columns}
          dataSource={alerts}
          loading={loading}
          rowKey="id"
          pagination={{ pageSize: 10 }}
          locale={{ emptyText: '暂无待处理告警' }}
        />
      </div>

      {/* 确认模态框 */}
      <Modal
        title="确认告警"
        open={ackModalVisible}
        onCancel={() => setAckModalVisible(false)}
        onOk={() => ackForm.submit()}
      >
        <Form form={ackForm} layout="vertical" onFinish={handleAcknowledge}>
          <Form.Item
            name="acknowledged_by"
            label="确认人"
            rules={[{ required: true, message: '请输入确认人' }]}
          >
            <Input placeholder="例如：bennett@company.com" />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  )
}
