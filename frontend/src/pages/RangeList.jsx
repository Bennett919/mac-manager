import React, { useState, useEffect } from 'react'
import { Card, Table, Tag, Button, Modal, Form, Input, Select, message, Space } from 'antd'
import { macAPI } from '../services/api'
import dayjs from 'dayjs'

const { TextArea } = Input
const { Option } = Select

export function RangeList() {
  const [ranges, setRanges] = useState([])
  const [loading, setLoading] = useState(true)
  const [bindModalVisible, setBindModalVisible] = useState(false)
  const [recycleModalVisible, setRecycleModalVisible] = useState(false)
  const [currentRange, setCurrentRange] = useState(null)
  const [bindForm] = Form.useForm()
  const [recycleForm] = Form.useForm()

  useEffect(() => {
    loadRanges()
  }, [])

  const loadRanges = async () => {
    try {
      // TODO: 后端需要添加列表接口
      // 暂时手动加载已知的号段
      const range1 = await macAPI.getRange(1)
      setRanges([range1])
    } catch (error) {
      console.error('Failed to load ranges:', error)
      message.error('加载号段列表失败')
    } finally {
      setLoading(false)
    }
  }

  const handleBind = async (values) => {
    try {
      await macAPI.bindRange(currentRange.id, {
        pms_key_configure_id: values.pms_key_configure_id,
        pms_order_id: values.pms_order_id,
        allocated_by: values.allocated_by,
        expiry_days: values.expiry_days || 30
      })
      message.success('绑定成功')
      setBindModalVisible(false)
      bindForm.resetFields()
      loadRanges()
    } catch (error) {
      message.error('绑定失败：' + error.message)
    }
  }

  const handleRecycle = async (values) => {
    try {
      await macAPI.recycleRange(currentRange.id, values.recycle_reason, values.operator)
      message.success('回收成功')
      setRecycleModalVisible(false)
      recycleForm.resetFields()
      loadRanges()
    } catch (error) {
      message.error('回收失败：' + error.message)
    }
  }

  const columns = [
    {
      title: '号段 ID',
      dataIndex: 'id',
      key: 'id',
      width: 80
    },
    {
      title: 'MAC 范围',
      key: 'range',
      render: (_, record) => `${record.start_mac} ~ ${record.end_mac}`
    },
    {
      title: '总数',
      dataIndex: 'total_count',
      key: 'total_count',
      width: 100
    },
    {
      title: '已激活',
      dataIndex: 'activated_count',
      key: 'activated_count',
      width: 100
    },
    {
      title: '状态',
      dataIndex: 'status',
      key: 'status',
      width: 100,
      render: (status) => {
        const colorMap = {
          idle: 'default',
          allocated: 'processing',
          activated: 'success',
          recycled: 'warning'
        }
        return <Tag color={colorMap[status]}>{status}</Tag>
      }
    },
    {
      title: 'PMS Key',
      dataIndex: 'pms_key_configure_id',
      key: 'pms_key_configure_id',
      ellipsis: true
    },
    {
      title: '分配时间',
      dataIndex: 'allocated_at',
      key: 'allocated_at',
      width: 180,
      render: (time) => time ? dayjs(time).format('YYYY-MM-DD HH:mm:ss') : '-'
    },
    {
      title: '操作',
      key: 'action',
      width: 200,
      render: (_, record) => (
        <Space>
          <Button
            size="small"
            onClick={() => {
              setCurrentRange(record)
              setBindModalVisible(true)
            }}
            disabled={record.status !== 'idle'}
          >
            绑定
          </Button>
          <Button
            size="small"
            danger
            onClick={() => {
              setCurrentRange(record)
              setRecycleModalVisible(true)
            }}
            disabled={record.status === 'idle' || record.status === 'recycled'}
          >
            回收
          </Button>
        </Space>
      )
    }
  ]

  return (
    <div>
      <div className="card">
        <div className="card-title">号段列表</div>
        <Table
          columns={columns}
          dataSource={ranges}
          loading={loading}
          rowKey="id"
          pagination={{ pageSize: 10 }}
        />
      </div>

      {/* 绑定模态框 */}
      <Modal
        title="绑定 PMS"
        open={bindModalVisible}
        onCancel={() => setBindModalVisible(false)}
        onOk={() => bindForm.submit()}
      >
        <Form form={bindForm} layout="vertical" onFinish={handleBind}>
          <Form.Item
            name="pms_key_configure_id"
            label="PMS Key 配置 ID"
            rules={[{ required: true, message: '请输入 PMS Key 配置 ID' }]}
          >
            <Input placeholder="例如：key_cfg_001" />
          </Form.Item>
          <Form.Item
            name="pms_order_id"
            label="PMS 订单 ID"
            rules={[{ required: true, message: '请输入 PMS 订单 ID' }]}
          >
            <Input placeholder="例如：order_20260313" />
          </Form.Item>
          <Form.Item
            name="allocated_by"
            label="操作人"
            rules={[{ required: true, message: '请输入操作人' }]}
          >
            <Input placeholder="例如：bennett@company.com" />
          </Form.Item>
          <Form.Item
            name="expiry_days"
            label="超时天数"
            initialValue={30}
          >
            <Input type="number" placeholder="默认 30 天" />
          </Form.Item>
        </Form>
      </Modal>

      {/* 回收模态框 */}
      <Modal
        title="回收号段"
        open={recycleModalVisible}
        onCancel={() => setRecycleModalVisible(false)}
        onOk={() => recycleForm.submit()}
      >
        <Form form={recycleForm} layout="vertical" onFinish={handleRecycle}>
          <Form.Item
            name="recycle_reason"
            label="回收原因"
            rules={[{ required: true, message: '请输入回收原因' }]}
          >
            <TextArea rows={3} placeholder="例如：订单取消、生产完成等" />
          </Form.Item>
          <Form.Item
            name="operator"
            label="操作人"
            rules={[{ required: true, message: '请输入操作人' }]}
          >
            <Input placeholder="例如：bennett@company.com" />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  )
}
