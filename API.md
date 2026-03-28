# MAC Manager API 文档

## 认证

所有 API 请求需要携带 API Key，支持三种方式：

1. **Header**: `X-API-Key: your_api_key`
2. **Bearer Token**: `Authorization: Bearer your_api_key`
3. **Query 参数**: `?api_key=your_api_key`

---

## API 接口

### 1. 健康检查

```http
GET /health
```

**响应:**
```json
{"status": "healthy"}
```

---

### 2. 导入 MAC 号段

```http
POST /api/v1/ranges/import
```

**请求体:**
```json
{
  "start_mac": "00:1A:2B:00:00:00",
  "end_mac": "00:1A:2B:00:00:FF",
  "pms_key_configure_id": "key_cfg_001",
  "pms_order_id": "order_12345"
}
```

**响应:**
```json
{
  "range_id": 1,
  "start_mac": "00:1A:2B:00:00:00",
  "end_mac": "00:1A:2B:00:00:FF",
  "total_count": 256,
  "status": "idle"
}
```

**说明:**
- 号段导入后异步生成单个 MAC 记录
- 百万级号段可能需要几分钟完成

---

### 3. 绑定 PMS 订单

```http
POST /api/v1/ranges/{range_id}/bind
```

**请求体:**
```json
{
  "pms_key_configure_id": "key_cfg_001",
  "pms_order_id": "order_12345",
  "allocated_by": "operator@company.com",
  "expiry_days": 30
}
```

**响应:**
```json
{
  "range_id": 1,
  "status": "allocated"
}
```

**说明:**
- `expiry_days` 可选，默认 30 天
- 超期未激活的号段会生成告警

---

### 4. 查询号段详情

```http
GET /api/v1/ranges/{range_id}
```

**响应:**
```json
{
  "id": 1,
  "start_mac": "00:1A:2B:00:00:00",
  "end_mac": "00:1A:2B:00:00:FF",
  "total_count": 256,
  "pms_key_configure_id": "key_cfg_001",
  "pms_order_id": "order_12345",
  "status": "allocated",
  "allocated_at": "2026-03-13T10:00:00Z",
  "allocated_by": "operator@company.com",
  "activated_count": 12,
  "recycled_count": 0,
  "expiry_days": 30,
  "created_at": "2026-03-13T09:00:00Z",
  "updated_at": "2026-03-13T10:00:00Z"
}
```

---

### 5. 回收号段

```http
POST /api/v1/ranges/{range_id}/recycle
```

**请求体:**
```json
{
  "recycle_reason": "order_cancelled",
  "operator": "operator@company.com"
}
```

**响应:**
```json
{
  "range_id": 1,
  "status": "recycled"
}
```

**说明:**
- 回收后 MAC 地址返回空闲池
- `recycle_count` 累加用于追溯

---

### 6. 烧录激活回调

```http
POST /api/v1/activate
```

**请求体:**
```json
{
  "mac_address": "00:1A:2B:00:00:01",
  "sn": "SN123456789",
  "burn_time": "2026-03-13T10:00:00Z"
}
```

**响应:**
```json
{
  "success": true,
  "mac_address": "00:1A:2B:00:00:01",
  "activated_at": "now"
}
```

**说明:**
- MES 烧录成功后调用此接口
- `burn_time` 可选

---

### 7. 查询告警列表

```http
GET /api/v1/alerts?status=pending
```

**查询参数:**
- `status`: `pending` | `acknowledged` | `resolved` (默认 `pending`)

**响应:**
```json
{
  "alerts": [
    {
      "id": 1,
      "alert_type": "timeout_pending",
      "range_id": 1,
      "message": "号段 00:1A:2B:00:00:00-00:1A:2B:00:00:FF 已分配 30 天，激活率 19.1%，建议回收",
      "status": "pending",
      "created_at": "2026-03-13T10:00:00Z"
    }
  ]
}
```

---

### 8. 确认告警

```http
POST /api/v1/alerts/{alert_id}/acknowledge
```

**请求体:**
```json
{
  "acknowledged_by": "operator@company.com"
}
```

**响应:**
```json
{
  "alert_id": 1,
  "status": "acknowledged"
}
```

---

## 状态机

```
idle (空闲)
  ↓ [bind]
allocated (已分配) ──→ [timeout] → 告警
  ↓ [activate]                  ↓ [manual confirm]
activated (已激活)            recycled (已回收)
  ↓ [recycle]
recycled (已回收)
```

---

## 错误码

| 状态码 | 说明 |
|--------|------|
| 200 | 成功 |
| 400 | 请求参数错误 |
| 401 | API Key 无效 |
| 404 | 资源不存在 |
| 500 | 服务器内部错误 |

---

## 使用示例

```bash
# 导入号段
curl -X POST http://localhost:8080/api/v1/ranges/import \
  -H "X-API-Key: mac_dev_key_2026" \
  -H "Content-Type: application/json" \
  -d '{"start_mac":"00:1A:2B:00:00:00","end_mac":"00:1A:2B:00:00:FF"}'

# 绑定
curl -X POST http://localhost:8080/api/v1/ranges/1/bind \
  -H "X-API-Key: mac_dev_key_2026" \
  -H "Content-Type: application/json" \
  -d '{"allocated_by":"test@company.com"}'

# 激活
curl -X POST http://localhost:8080/api/v1/activate \
  -H "X-API-Key: mac_dev_key_2026" \
  -H "Content-Type: application/json" \
  -d '{"mac_address":"00:1A:2B:00:00:01","sn":"SN123456"}'
```
