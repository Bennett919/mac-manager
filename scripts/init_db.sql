-- MAC 地址管理系统 - 数据库初始化脚本
-- PostgreSQL 15+

-- MAC 号段表（PMS 绑定的基本单位）
CREATE TABLE IF NOT EXISTS mac_ranges (
    id BIGSERIAL PRIMARY KEY,
    start_mac VARCHAR(17) NOT NULL UNIQUE,
    end_mac VARCHAR(17) NOT NULL,
    total_count BIGINT NOT NULL,
    pms_key_configure_id VARCHAR(64),
    pms_order_id VARCHAR(64),
    status VARCHAR(20) DEFAULT 'idle',
    allocated_at TIMESTAMPTZ,
    allocated_by VARCHAR(64),
    activated_count BIGINT DEFAULT 0,
    recycled_count BIGINT DEFAULT 0,
    expiry_days INT DEFAULT 30,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

-- 单个 MAC 记录表（用于激活追踪）
CREATE TABLE IF NOT EXISTS mac_addresses (
    id BIGSERIAL PRIMARY KEY,
    mac_address VARCHAR(17) NOT NULL UNIQUE,
    range_id BIGINT REFERENCES mac_ranges(id) ON DELETE CASCADE,
    status VARCHAR(20) DEFAULT 'idle',
    sn VARCHAR(64),
    activated_at TIMESTAMPTZ,
    recycled_at TIMESTAMPTZ,
    recycle_reason VARCHAR(255),
    recycle_count INT DEFAULT 0,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- 操作日志表
CREATE TABLE IF NOT EXISTS mac_operation_logs (
    id BIGSERIAL PRIMARY KEY,
    range_id BIGINT REFERENCES mac_ranges(id),
    mac_address VARCHAR(17),
    operation VARCHAR(32) NOT NULL,
    pms_key_configure_id VARCHAR(64),
    pms_order_id VARCHAR(64),
    operator VARCHAR(64),
    details JSONB,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- 告警记录表
CREATE TABLE IF NOT EXISTS mac_alerts (
    id BIGSERIAL PRIMARY KEY,
    alert_type VARCHAR(32) NOT NULL,
    range_id BIGINT REFERENCES mac_ranges(id),
    message TEXT,
    status VARCHAR(20) DEFAULT 'pending',
    acknowledged_by VARCHAR(64),
    acknowledged_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- API Keys 表
CREATE TABLE IF NOT EXISTS api_keys (
    id BIGSERIAL PRIMARY KEY,
    key_hash VARCHAR(64) NOT NULL UNIQUE,
    name VARCHAR(64),
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- 索引优化
CREATE INDEX IF NOT EXISTS idx_mac_ranges_status ON mac_ranges(status);
CREATE INDEX IF NOT EXISTS idx_mac_ranges_pms_key ON mac_ranges(pms_key_configure_id);
CREATE INDEX IF NOT EXISTS idx_mac_addresses_status ON mac_addresses(status);
CREATE INDEX IF NOT EXISTS idx_mac_addresses_range ON mac_addresses(range_id);
CREATE INDEX IF NOT EXISTS idx_operation_logs_range ON mac_operation_logs(range_id);
CREATE INDEX IF NOT EXISTS idx_alerts_status ON mac_alerts(status);

-- 插入默认 API Key（开发环境）
-- Key: mac_dev_key_2026, SHA256 哈希
INSERT INTO api_keys (key_hash, name) 
VALUES ('e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855', 'PMS Development')
ON CONFLICT (key_hash) DO NOTHING;

-- 触发器：自动更新 updated_at
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER update_mac_ranges_updated_at BEFORE UPDATE ON mac_ranges
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
