#!/bin/bash

echo "=== MAC Manager 开发环境启动 ==="

# 检查数据库
echo "检查数据库容器..."
if ! docker ps | grep -q mac-postgres; then
    echo "启动 PostgreSQL..."
    sg docker -c "docker run -d --name mac-postgres -e POSTGRES_DB=mac_manager -e POSTGRES_USER=mac_admin -e POSTGRES_PASSWORD=mac_dev_2026 -p 5432:5432 -v mac_data:/var/lib/postgresql/data postgres:15"
    sleep 3
fi

# 初始化数据库（如果未初始化）
echo "检查数据库 schema..."
if ! sg docker -c "docker exec mac-postgres psql -U mac_admin -d mac_manager -c '\dt'" 2>&1 | grep -q mac_ranges; then
    echo "初始化数据库..."
    sg docker -c "docker cp scripts/init_db.sql mac-postgres:/tmp/init.sql"
    sg docker -c "docker exec mac-postgres psql -U mac_admin -d mac_manager -f /tmp/init.sql"
fi

# 启动后端
echo "启动后端 API 服务..."
cd "$(dirname "$0")/.."
if ! pgrep -f "bin/server" > /dev/null; then
    ./bin/server &
    sleep 2
fi

# 启动前端
echo "启动前端开发服务器..."
cd frontend
if [ ! -d "node_modules" ]; then
    echo "安装前端依赖..."
    npm install
fi
npm run dev &

echo ""
echo "=== 服务已启动 ==="
echo "后端 API: http://localhost:8080"
echo "前端界面：http://localhost:3000"
echo "健康检查：curl http://localhost:8080/health"
