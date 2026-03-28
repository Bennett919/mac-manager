# MAC Manager 部署指南

## MVP 阶段 - 本地开发环境

### 1. 启动 PostgreSQL

```bash
cd mac-manager
make db-up
```

验证数据库运行：
```bash
docker ps | grep mac-postgres
```

### 2. 初始化数据库

```bash
make db-init
```

### 3. 启动服务

```bash
# 开发模式（热重载）
make dev

# 或生产模式
make build
./bin/server
```

### 4. 运行测试

```bash
# 自动测试脚本
./scripts/test-api.sh

# 或手动测试
curl http://localhost:8080/health
```

---

## 生产环境 - Home Lab 部署

### 1. 准备 PostgreSQL

```bash
# 创建生产数据库
docker run -d \
  --name mac-postgres-prod \
  -e POSTGRES_DB=mac_manager \
  -e POSTGRES_USER=mac_admin \
  -e POSTGRES_PASSWORD=<强密码> \
  -p 5432:5432 \
  -v /data/mac-manager/postgres:/var/lib/postgresql/data \
  --restart unless-stopped \
  postgres:15-alpine

# 初始化
docker exec -i mac-postgres-prod psql -U mac_admin -d mac_manager < scripts/init_db.sql
```

### 2. 配置环境变量

创建 `.env` 文件：
```bash
DB_HOST=192.168.1.x
DB_PORT=5432
DB_USER=mac_admin
DB_PASSWORD=<强密码>
DB_NAME=mac_manager

SERVER_PORT=8080
SERVER_HOST=0.0.0.0

API_KEYS=prod_api_key_2026,<PMS 系统分配的 Key>

ENV=production
```

### 3. 编译部署

```bash
# 编译
/usr/local/go/bin/go build -o bin/server cmd/server/main.go

# 使用 systemd 管理
sudo tee /etc/systemd/system/mac-manager.service > /dev/null <<EOF
[Unit]
Description=MAC Address Manager Service
After=network.target docker.service

[Service]
Type=simple
User=openclaw_user
WorkingDirectory=/home/openclaw_user/.openclaw/workspace-musk-agent/mac-manager
EnvironmentFile=/home/openclaw_user/.openclaw/workspace-musk-agent/mac-manager/.env
ExecStart=/home/openclaw_user/.openclaw/workspace-musk-agent/mac-manager/bin/server
Restart=always
RestartSec=10

[Install]
WantedBy=multi-user.target
EOF

# 启动服务
sudo systemctl daemon-reload
sudo systemctl enable mac-manager
sudo systemctl start mac-manager

# 查看状态
sudo systemctl status mac-manager
```

### 4. Nginx 反向代理

```nginx
server {
    listen 80;
    server_name mac-manager.yourdomain.com;

    location / {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    }
}
```

---

## 定时任务 - 超期检查

创建定时任务检查超期号段：

```bash
# 编辑 crontab
crontab -e

# 每天凌晨 2 点执行检查
0 2 * * * /home/openclaw_user/.openclaw/workspace-musk-agent/mac-manager/scripts/check-timeout.sh
```

检查脚本 `scripts/check-timeout.sh`：
```bash
#!/bin/bash
source /home/openclaw_user/.openclaw/workspace-musk-agent/mac-manager/.env

psql -h $DB_HOST -U $DB_USER -d $DB_NAME <<EOF
SELECT id, start_mac, end_mac, allocated_at, activated_count, total_count
FROM mac_ranges
WHERE status = 'allocated'
  AND allocated_at < NOW() - (expiry_days || ' days')::INTERVAL
  AND activated_count < total_count / 2;
EOF
```

---

## 备份策略

### 数据库备份

```bash
# 备份脚本
cat > /home/openclaw_user/.openclaw/workspace-musk-agent/mac-manager/scripts/backup.sh <<EOF
#!/bin/bash
BACKUP_DIR=/data/mac-manager/backups
DATE=\$(date +%Y%m%d_%H%M%S)

docker exec mac-postgres-prod pg_dump -U mac_admin mac_manager > \$BACKUP_DIR/mac_manager_\$DATE.sql

# 保留最近 30 天备份
find \$BACKUP_DIR -name "*.sql" -mtime +30 -delete
EOF

chmod +x scripts/backup.sh

# 每天备份
echo "0 3 * * * /home/openclaw_user/.openclaw/workspace-musk-agent/mac-manager/scripts/backup.sh" | crontab -
```

---

## 监控告警

### 1. 健康检查端点

```bash
curl http://localhost:8080/health
```

### 2. 日志查看

```bash
# systemd 日志
sudo journalctl -u mac-manager -f

# 应用日志（如果配置了文件输出）
tail -f /var/log/mac-manager/*.log
```

### 3. 告警集成（后期）

- 飞书机器人 webhook
- 邮件通知
- Prometheus + Grafana 监控

---

## 故障排查

### 数据库连接失败

```bash
# 检查数据库容器
docker ps | grep mac-postgres

# 测试连接
docker exec mac-postgres psql -U mac_admin -d mac_manager -c "SELECT 1"

# 查看日志
docker logs mac-postgres
```

### 服务启动失败

```bash
# 检查端口占用
lsof -i :8080

# 检查环境变量
cat .env

# 手动启动查看错误
./bin/server
```

### API 调用失败

```bash
# 测试健康检查
curl http://localhost:8080/health

# 检查 API Key
curl -H "X-API-Key: your_key" http://localhost:8080/api/v1/alerts

# 查看详细错误
curl -v http://localhost:8080/api/v1/ranges/1
```

---

## 性能优化

### 1. 数据库索引

已创建索引：
- `idx_mac_ranges_status`
- `idx_mac_ranges_pms_key`
- `idx_mac_addresses_status`
- `idx_mac_addresses_range`

### 2. 批量操作

- MAC 导入：每批 10000 条
- 使用事务保证一致性

### 3. 连接池

```go
// 在 database/postgres.go 中配置
db.SetMaxOpenConns(25)
db.SetMaxIdleConns(5)
db.SetConnMaxLifetime(5 * time.Minute)
```

---

## 升级流程

1. 停止服务：`sudo systemctl stop mac-manager`
2. 备份数据库：`./scripts/backup.sh`
3. 编译新版本：`go build -o bin/server cmd/server/main.go`
4. 执行迁移（如有）：`psql -f scripts/migration_xxx.sql`
5. 启动服务：`sudo systemctl start mac-manager`
6. 验证健康：`curl http://localhost:8080/health`
