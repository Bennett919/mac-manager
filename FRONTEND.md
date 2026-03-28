# 前端使用说明

## 快速访问

**前端界面**: http://localhost:3001/dev.html

**后端 API**: http://localhost:8080

## 启动方式

### 方式一：简单 HTTP 服务器（当前使用）

```bash
cd frontend
python3 -m http.server 3001
```

### 方式二：Vite 开发服务器（需要修复 npm 依赖）

```bash
cd frontend
npm install
npm run dev
```

## 功能页面

### 仪表盘
- 号段总数、MAC 总数、已激活数量统计
- 待处理告警数量
- 号段列表（状态、PMS Key、操作按钮）

### 导入号段
- 输入起始和结束 MAC 地址
- 可选填写 PMS Key 配置 ID 和订单 ID
- 显示导入结果

### 号段管理
- 绑定 PMS（空闲号段）
- 回收号段（已分配号段）

### 告警中心
- 显示待处理告警列表
- 确认告警（人工回收流程）

## 技术栈

- React 18（CDN 方式加载）
- Axios（HTTP 请求）
- Day.js（日期处理）
- 原生 CSS（无 UI 框架依赖）

## 配置

API 配置在 `dev.html` 中：

```javascript
const API_BASE = '/api/v1';
const API_KEY = 'mac_dev_key_2026';
```

如需连接远程后端，修改 API_BASE 即可。
