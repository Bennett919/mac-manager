import React, { useState, useEffect } from 'react'
import { Layout, Menu, message } from 'antd'
import { Dashboard } from './pages/Dashboard'
import { RangeList } from './pages/RangeList'
import { ImportRange } from './pages/ImportRange'
import { Alerts } from './pages/Alerts'

const { Header, Content, Sider } = Layout

export default function App() {
  const [currentPage, setCurrentPage] = useState('dashboard')

  const renderPage = () => {
    switch (currentPage) {
      case 'dashboard':
        return <Dashboard />
      case 'ranges':
        return <RangeList />
      case 'import':
        return <ImportRange />
      case 'alerts':
        return <Alerts />
      default:
        return <Dashboard />
    }
  }

  return (
    <Layout className="app-container">
      <Header className="app-header">
        <h1>MAC 地址管理系统</h1>
      </Header>
      <Layout>
        <Sider width={200} theme="light">
          <Menu
            mode="inline"
            selectedKeys={[currentPage]}
            style={{ height: '100%', borderRight: 0 }}
            onClick={({ key }) => setCurrentPage(key)}
          >
            <Menu.Item key="dashboard">📊 仪表盘</Menu.Item>
            <Menu.Item key="ranges">📋 号段管理</Menu.Item>
            <Menu.Item key="import">📥 导入号段</Menu.Item>
            <Menu.Item key="alerts">⚠️ 告警中心</Menu.Item>
          </Menu>
        </Sider>
        <Content className="app-content">
          {renderPage()}
        </Content>
      </Layout>
    </Layout>
  )
}
