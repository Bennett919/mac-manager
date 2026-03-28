# MAC Address Manager

MAC 地址管理系统 - 用于追踪和管理 MAC 地址号段的分配、激活和回收。

## 快速开始

### 方式一：一键启动（推荐）

```bash
./scripts/start-dev.sh
```

自动启动数据库、后端 API 和前端界面。

### 方式二：手动启动

**1. 启动数据库**

```bash
make db-up
```

**2. 初始化数据库**

```bash
make db-init
```

**3. 启动后端 API**

```bash
make dev
```

**4. 启动前端（新终端）**

```bash
cd frontend
npm install
npm run dev
```

### 4. 测试 API

```bash
# 健康检查
curl http://localhost:8080/health

# 导入号段
curl -X POST http://localhost:8080/api/v1/ranges/import \
  -H "X-API-Key: mac_dev_key_2026" \
  -H "Content-Type: application/json" \
  -d '{"start_mac":"00:1A:2B:00:00:00","end_mac":"00:1A:2B:00:00:FF"}'

# 绑定 PMS
curl -X POST http://localhost:8080/api/v1/ranges/1/bind \
  -H "X-API-Key: mac_dev_key_2026" \
  -H "Content-Type: application/json" \
  -d '{"allocated_by":"test@company.com","expiry_days":30}'

# 烧录激活
curl -X POST http://localhost:8080/api/v1/activate \
  -H "X-API-Key: mac_dev_key_2026" \
  -H "Content-Type: application/json" \
  -d '{"mac_address":"00:1A:2B:00:00:01","sn":"SN123456"}'

# 查询号段状态
curl http://localhost:8080/api/v1/ranges/1 \
  -H "X-API-Key: mac_dev_key_2026"

# 查询告警
curl http://localhost:8080/api/v1/alerts \
  -H "X-API-Key: mac_dev_key_2026"
```

## API 接口

### 号段管理

| 方法 | 路径 | 描述 |
|------|------|------|
| POST | /api/v1/ranges/import | 导入 MAC 号段 |
| GET | /api/v1/ranges/{id} | 查询号段详情 |
| POST | /api/v1/ranges/{id}/bind | 绑定 PMS 订单 |
| POST | /api/v1/ranges/{id}/recycle | 回收号段 |

### 激活回调

| 方法 | 路径 | 描述 |
|------|------|------|
| POST | /api/v1/activate | MES 烧录激活回调 |

### 告警管理

| 方法 | 路径 | 描述 |
|------|------|------|
| GET | /api/v1/alerts | 查询告警列表 |
| POST | /api/v1/alerts/{id}/acknowledge | 确认告警 |

## 配置

复制 `.env.example` 为 `.env` 并修改配置：

```bash
cp .env.example .env
```

## 数据库状态机

```
idle (空闲)
  ↓ [bind]
allocated (已分配)
  ↓ [activate]
activated (已激活)
  ↓ [recycle]
recycled (已回收)
```

## 项目结构

```
mac-manager/
├── cmd/server/main.go      # 程序入口
├── internal/
│   ├── config/             # 配置加载
│   ├── database/           # 数据库连接
│   ├── handlers/           # HTTP 处理器
│   ├── middleware/         # 中间件
│   ├── models/             # 数据模型
│   └── services/           # 业务逻辑
├── scripts/
│   └── init_db.sql         # 数据库初始化脚本
└── Makefile                # 快捷命令
```
