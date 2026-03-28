# MAC Manager Frontend

基于 React + Vite + Ant Design 的前端管理界面。

## 功能

- 📊 仪表盘 - 查看统计数据和最近号段
- 📋 号段管理 - 绑定 PMS、回收号段
- 📥 导入号段 - 批量导入 MAC 地址
- ⚠️ 告警中心 - 处理超期告警

## 快速开始

### 1. 安装依赖

```bash
cd frontend
npm install
```

### 2. 启动开发服务器

```bash
npm run dev
```

访问 http://localhost:3000

### 3. 构建生产版本

```bash
npm run build
```

## 配置

API 配置在 `src/services/api.js`：

```javascript
const API_BASE = '/api/v1'  // 开发环境通过 Vite 代理到后端
const API_KEY = 'mac_dev_key_2026'
```

## 页面说明

### 仪表盘
- 号段总数、MAC 总数、已激活数量
- 待处理告警数量
- 最近号段列表

### 号段管理
- 查看所有号段状态
- 绑定 PMS（空闲号段）
- 回收号段（已分配号段）

### 导入号段
- 输入起始和结束 MAC 地址
- 可选填写 PMS Key 和订单 ID
- 显示导入结果

### 告警中心
- 显示待处理告警
- 确认告警（人工回收流程）
