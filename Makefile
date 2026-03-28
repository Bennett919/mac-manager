.PHONY: dev db-init db-clean db-shell test build run

# 启动开发服务器
dev:
	go run cmd/server/main.go

# 初始化数据库
db-init:
	docker exec -i mac-postgres psql -U mac_admin -d mac_manager -f - < scripts/init_db.sql

# 清理数据库容器
db-clean:
	docker rm -f mac-postgres 2>/dev/null || true
	docker volume rm mac_data 2>/dev/null || true

# 启动数据库容器
db-up:
	docker run -d \
		--name mac-postgres \
		-e POSTGRES_DB=mac_manager \
		-e POSTGRES_USER=mac_admin \
		-e POSTGRES_PASSWORD=mac_dev_2026 \
		-p 5432:5432 \
		-v mac_data:/var/lib/postgresql/data \
		postgres:15-alpine

# 进入数据库 Shell
db-shell:
	docker exec -it mac-postgres psql -U mac_admin -d mac_manager

# 运行测试
test:
	go test ./... -v

# 构建
build:
	go build -o bin/server cmd/server/main.go

# 运行生产版本
run: build
	./bin/server

# 格式化代码
fmt:
	go fmt ./...

# 代码检查
lint:
	go vet ./...
