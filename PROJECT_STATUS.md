# MAC Manager 项目状态

**创建时间:** 2026-03-13  
**阶段:** MVP 开发完成  

---

## 已完成功能

### 核心功能
- [x] PostgreSQL 数据库 Schema 设计
- [x] MAC 号段导入 API
- [x] PMS 订单绑定 API
- [x] 烧录激活回调 API
- [x] 号段回收 API
- [x] 告警查询与确认 API
- [x] API Key 认证中间件
- [x] 操作日志记录

### 数据模型
- [x] mac_ranges - MAC 号段表
- [x] mac_addresses - 单个 MAC 记录表
- [x] mac_operation_logs - 操作日志表
- [x] mac_alerts - 告警记录表
- [x] api_keys - API 密钥表

### 状态机
```
idle → allocated → activated
                ↓
            recycled
```

### 代码结构
```
mac-manager/
├── cmd/server/main.go          # 程序入口
├── internal/
│   ├── config/config.go        # 配置加载
│   ├── database/postgres.go    # 数据库连接
│   ├── handlers/               # HTTP 处理器
│   │   ├── ranges.go
│   │   ├── activate.go
│   │   └── alerts.go
│   ├── middleware/auth.go      # API Key 认证
│   ├── models/range.go         # 数据模型
│   └── services/mac.go         # 业务逻辑
├── scripts/
│   ├── init_db.sql             # 数据库初始化
│   └── test-api.sh             # API 测试脚本
├── Makefile                    # 快捷命令
├── README.md                   # 使用说明
├── API.md                      # API 文档
└── DEPLOY.md                   # 部署指南
```

---

## 待完成功能

### Phase 2 - PMS 集成
- [ ] PMS 接口文档对齐
- [ ] PMS 系统联调测试
- [ ] 批量导入优化（支持 CSV/Excel 文件上传）
- [ ] 号段导入进度查询

### Phase 3 - MES 集成
- [ ] MES 烧录系统对接
- [ ] 批量激活支持
- [ ] 激活失败重试机制

### Phase 4 - 自动化回收
- [ ] 定时任务检查超期号段
- [ ] 自动回收规则配置化
- [ ] 回收前通知机制

### Phase 5 - 监控告警
- [ ] 飞书机器人通知集成
- [ ] 空闲 MAC 库存告警
- [ ] 回收率异常告警
- [ ] Prometheus 指标暴露

### Phase 6 - 管理界面
- [ ] 简易 Web 管理面板
- [ ] 号段状态可视化
- [ ] 操作日志查询界面

---

## 已知问题

1. **批量导入性能**: 百万级 MAC 插入可能需要优化（分批大小、并发插入）
2. **回收逻辑**: 当前回收实现简化，需要完善事务处理
3. **API Key 管理**: 目前硬编码在配置文件，需要支持动态管理

---

## 快速启动

```bash
cd mac-manager

# 1. 启动数据库
make db-up

# 2. 初始化数据库
make db-init

# 3. 启动服务
make dev

# 4. 运行测试
./scripts/test-api.sh
```

---

## API 测试示例

```bash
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

# 激活
curl -X POST http://localhost:8080/api/v1/activate \
  -H "X-API-Key: mac_dev_key_2026" \
  -H "Content-Type: application/json" \
  -d '{"mac_address":"00:1A:2B:00:00:01","sn":"SN123456"}'

# 查询状态
curl http://localhost:8080/api/v1/ranges/1 \
  -H "X-API-Key: mac_dev_key_2026"
```

---

## 下一步行动

1. **等待 PMS 接口文档** - 调整 API 字段对齐
2. **本地联调测试** - 验证完整流程
3. **部署到 Home Lab** - 生产环境准备
4. **对接 PMS 系统** - 集成测试
5. **对接 MES 系统** - 烧录回调测试

---

## 技术栈

- **语言:** Go 1.21+
- **数据库:** PostgreSQL 15
- **Web 框架:** Gorilla Mux
- **部署:** Docker + systemd
- **反向代理:** Nginx

---

**最后更新:** 2026-03-13
