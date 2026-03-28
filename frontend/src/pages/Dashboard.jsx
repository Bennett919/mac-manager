import React, { useState, useEffect } from 'react'
import { Card, Table, Tag, Space, Button, Statistic } from 'antd'
import { macAPI } from '../services/api'
import dayjs from 'dayjs'

export function Dashboard() {
  const [stats, setStats] = useState({
    totalRanges: 0,
    totalMACs: 0,
    activatedMACs: 0,
    pendingAlerts: 0
  })
  const [recentRanges, setRecentRanges] = useState([])
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    loadDashboardData()
  }, [])

  const loadDashboardData = async () => {
    try {
      // 加载告警
      const alertsData = await macAPI.getAlerts('pending')
      const pendingAlerts = alertsData.alerts?.length || 0

      // 加载号段列表
      const ranges = await macAPI.listRanges()
      const totalRanges = ranges.length
      const totalMACs = ranges.reduce((sum, r) => sum + r.total_count, 0)
      const activatedMACs = ranges.reduce((sum, r) => sum + r.activated_count, 0)

      setStats({ totalRanges, totalMACs, activatedMACs, pendingAlerts })
      setRecentRanges(ranges.slice(0, 10))
    } catch (error) {
      console.error('Failed to load dashboard:', error)
    } finally {
      setLoading(false)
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
      width: 100,
      render: (count, record) => `${count}/${record.total_count}`
    },
    {
      title: '激活率',
      key: 'rate',
      width: 100,
      render: (_, record) => {
        const rate = record.total_count > 0 
          ? ((record.activated_count / record.total_count) * 100).toFixed(1)
          : 0
        return `${rate}%`
      }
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
    }
  ]

  return (
    <div>
      <div className="stats-grid">
        <div className="stat-card">
          <div className="stat-value">{stats.totalRanges}</div>
          <div className="stat-label">号段总数</div>
        </div>
        <div className="stat-card">
          <div className="stat-value">{stats.totalMACs}</div>
          <div className="stat-label">MAC 总数</div>
        </div>
        <div className="stat-card">
          <div className="stat-value">{stats.activatedMACs}</div>
          <div className="stat-label">已激活</div>
        </div>
        <div className="stat-card">
          <div className="stat-value" style={{ color: stats.pendingAlerts > 0 ? '#ff4d4f' : '#52c41a' }}>
            {stats.pendingAlerts}
          </div>
          <div className="stat-label">待处理告警</div>
        </div>
      </div>

      <div className="card">
        <div className="card-title">最近号段</div>
        <Table
          columns={columns}
          dataSource={recentRanges}
          loading={loading}
          rowKey="id"
          pagination={{ pageSize: 10 }}
        />
      </div>
    </div>
  )
}
