#!/bin/bash

# MAC Manager API 测试脚本

BASE_URL="http://localhost:8080"
API_KEY="mac_dev_key_2026"

echo "=== MAC Manager API 测试 ==="
echo ""

# 1. 健康检查
echo "1. 健康检查..."
curl -s "$BASE_URL/health" | jq .
echo ""

# 2. 导入号段
echo "2. 导入 MAC 号段..."
IMPORT_RESP=$(curl -s -X POST "$BASE_URL/api/v1/ranges/import" \
  -H "X-API-Key: $API_KEY" \
  -H "Content-Type: application/json" \
  -d '{"start_mac":"00:1A:2B:00:00:00","end_mac":"00:1A:2B:00:00:FF"}')
echo $IMPORT_RESP | jq .
RANGE_ID=$(echo $IMPORT_RESP | jq -r '.range_id')
echo ""

# 3. 绑定 PMS
echo "3. 绑定 PMS 订单..."
curl -s -X POST "$BASE_URL/api/v1/ranges/$RANGE_ID/bind" \
  -H "X-API-Key: $API_KEY" \
  -H "Content-Type: application/json" \
  -d '{"pms_key_configure_id":"key_cfg_001","pms_order_id":"order_12345","allocated_by":"test@company.com","expiry_days":30}' | jq .
echo ""

# 4. 查询号段状态
echo "4. 查询号段状态..."
curl -s "$BASE_URL/api/v1/ranges/$RANGE_ID" \
  -H "X-API-Key: $API_KEY" | jq .
echo ""

# 5. 烧录激活
echo "5. 烧录激活 (MAC: 00:1A:2B:00:00:01)..."
curl -s -X POST "$BASE_URL/api/v1/activate" \
  -H "X-API-Key: $API_KEY" \
  -H "Content-Type: application/json" \
  -d '{"mac_address":"00:1A:2B:00:00:01","sn":"SN123456789"}' | jq .
echo ""

# 6. 再次查询号段状态 (查看激活计数)
echo "6. 查询号段状态 (激活后)..."
curl -s "$BASE_URL/api/v1/ranges/$RANGE_ID" \
  -H "X-API-Key: $API_KEY" | jq .
echo ""

# 7. 查询告警
echo "7. 查询告警列表..."
curl -s "$BASE_URL/api/v1/alerts" \
  -H "X-API-Key: $API_KEY" | jq .
echo ""

echo "=== 测试完成 ==="
