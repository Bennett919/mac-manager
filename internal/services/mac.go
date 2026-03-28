package services

import (
	"database/sql"
	"encoding/hex"
	"fmt"
	"strings"
	"time"
)

// MAC 地址工具函数

// ParseMAC 将字符串 MAC 转换为整数
func ParseMAC(mac string) (uint64, error) {
	mac = strings.ReplaceAll(mac, ":", "")
	mac = strings.ReplaceAll(mac, "-", "")
	
	val, err := hex.DecodeString(mac)
	if err != nil {
		return 0, err
	}
	
	var result uint64
	for _, b := range val {
		result = (result << 8) | uint64(b)
	}
	return result, nil
}

// FormatMAC 将整数转换为 MAC 字符串格式
func FormatMAC(val uint64) string {
	return fmt.Sprintf("%02X:%02X:%02X:%02X:%02X:%02X",
		(val>>40)&0xFF, (val>>32)&0xFF, (val>>24)&0xFF,
		(val>>16)&0xFF, (val>>8)&0xFF, val&0xFF)
}

// IsValidMAC 验证 MAC 地址格式
func IsValidMAC(mac string) bool {
	if len(mac) != 17 {
		return false
	}
	_, err := ParseMAC(mac)
	return err == nil
}

// CalculateMACCount 计算号段中的 MAC 数量
func CalculateMACCount(startMAC, endMAC string) (int64, error) {
	start, err := ParseMAC(startMAC)
	if err != nil {
		return 0, err
	}
	
	end, err := ParseMAC(endMAC)
	if err != nil {
		return 0, err
	}
	
	if end < start {
		return 0, fmt.Errorf("end MAC must be greater than start MAC")
	}
	
	return int64(end - start + 1), nil
}

// GenerateMACs 生成号段中的所有 MAC 地址
func GenerateMACs(startMAC, endMAC string) ([]string, error) {
	start, err := ParseMAC(startMAC)
	if err != nil {
		return nil, err
	}
	
	end, err := ParseMAC(endMAC)
	if err != nil {
		return nil, err
	}
	
	if end < start {
		return nil, fmt.Errorf("end MAC must be greater than start MAC")
	}
	
	count := end - start + 1
	if count > 1000000 {
		return nil, fmt.Errorf("too many MACs to generate: %d", count)
	}
	
	macs := make([]string, 0, count)
	for i := start; i <= end; i++ {
		macs = append(macs, FormatMAC(i))
	}
	
	return macs, nil
}

// 数据库操作服务

type MACService struct {
	db *sql.DB
}

func NewMACService(db *sql.DB) *MACService {
	return &MACService{db: db}
}

// CreateRange 创建 MAC 号段
func (s *MACService) CreateRange(startMAC, endMAC, pmsKeyID, pmsOrderID string) (int64, error) {
	count, err := CalculateMACCount(startMAC, endMAC)
	if err != nil {
		return 0, err
	}
	
	var rangeID int64
	err = s.db.QueryRow(`
		INSERT INTO mac_ranges (start_mac, end_mac, total_count, pms_key_configure_id, pms_order_id, status)
		VALUES ($1, $2, $3, $4, $5, 'idle')
		RETURNING id
	`, startMAC, endMAC, count, pmsKeyID, pmsOrderID).Scan(&rangeID)
	
	if err != nil {
		return 0, err
	}
	
	return rangeID, nil
}

// BatchInsertMACs 批量插入 MAC 地址
func (s *MACService) BatchInsertMACs(rangeID int64, startMAC, endMAC string, batchSize int) error {
	macs, err := GenerateMACs(startMAC, endMAC)
	if err != nil {
		return err
	}
	
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	
	stmt, err := tx.Prepare(`
		INSERT INTO mac_addresses (mac_address, range_id, status)
		VALUES ($1, $2, 'idle')
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	
	for i := 0; i < len(macs); i += batchSize {
		end := i + batchSize
		if end > len(macs) {
			end = len(macs)
		}
		
		for _, mac := range macs[i:end] {
			if _, err := stmt.Exec(mac, rangeID); err != nil {
				return err
			}
		}
	}
	
	return tx.Commit()
}

// BindRange 绑定号段到 PMS
func (s *MACService) BindRange(rangeID int64, pmsKeyID, pmsOrderID, operator string, expiryDays int) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	
	now := time.Now()
	
	// 更新号段状态
	_, err = tx.Exec(`
		UPDATE mac_ranges 
		SET status = 'allocated', 
		    allocated_at = $1, 
		    allocated_by = $2,
		    pms_key_configure_id = COALESCE($3, pms_key_configure_id),
		    pms_order_id = COALESCE($4, pms_order_id),
		    expiry_days = $5
		WHERE id = $6
	`, now, operator, pmsKeyID, pmsOrderID, expiryDays, rangeID)
	if err != nil {
		return err
	}
	
	// 更新 MAC 地址状态
	_, err = tx.Exec(`
		UPDATE mac_addresses 
		SET status = 'allocated' 
		WHERE range_id = $1 AND status = 'idle'
	`, rangeID)
	if err != nil {
		return err
	}
	
	// 记录日志
	_, err = tx.Exec(`
		INSERT INTO mac_operation_logs (range_id, operation, pms_key_configure_id, pms_order_id, operator)
		VALUES ($1, 'allocate', $2, $3, $4)
	`, rangeID, pmsKeyID, pmsOrderID, operator)
	if err != nil {
		return err
	}
	
	return tx.Commit()
}

// ActivateMAC 激活单个 MAC
func (s *MACService) ActivateMAC(mac, sn string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	
	// 更新 MAC 状态
	_, err = tx.Exec(`
		UPDATE mac_addresses 
		SET status = 'activated', sn = $1, activated_at = NOW()
		WHERE mac_address = $2 AND status IN ('idle', 'allocated')
	`, sn, mac)
	if err != nil {
		return err
	}
	
	// 更新号段激活计数
	_, err = tx.Exec(`
		UPDATE mac_ranges 
		SET activated_count = activated_count + 1,
		    status = CASE 
		        WHEN activated_count + 1 >= total_count THEN 'activated' 
		        ELSE status 
		    END,
		    updated_at = NOW()
		WHERE id = (SELECT range_id FROM mac_addresses WHERE mac_address = $1)
	`, mac)
	if err != nil {
		return err
	}
	
	// 记录日志
	_, err = tx.Exec(`
		INSERT INTO mac_operation_logs (mac_address, operation, details)
		VALUES ($1, 'activate', $2)
	`, mac, fmt.Sprintf(`{"sn": "%s"}`, sn))
	if err != nil {
		return err
	}
	
	return tx.Commit()
}



// GetRange 获取号段详情
func (s *MACService) GetRange(rangeID int64) (*RangeInfo, error) {
	var r RangeInfo
	err := s.db.QueryRow(`
		SELECT id, start_mac, end_mac, total_count, pms_key_configure_id, pms_order_id,
		       status, allocated_at, allocated_by, activated_count, recycled_count,
		       expiry_days, created_at, updated_at
		FROM mac_ranges WHERE id = $1
	`, rangeID).Scan(
		&r.ID, &r.StartMAC, &r.EndMAC, &r.TotalCount, &r.PMSKeyConfigureID, &r.PMSOrderID,
		&r.Status, &r.AllocatedAt, &r.AllocatedBy, &r.ActivatedCount, &r.RecycledCount,
		&r.ExpiryDays, &r.CreatedAt, &r.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &r, nil
}

type RangeInfo struct {
	ID                int64      `json:"id"`
	StartMAC          string     `json:"start_mac"`
	EndMAC            string     `json:"end_mac"`
	TotalCount        int64      `json:"total_count"`
	PMSKeyConfigureID string     `json:"pms_key_configure_id,omitempty"`
	PMSOrderID        string     `json:"pms_order_id,omitempty"`
	Status            string     `json:"status"`
	AllocatedAt       *time.Time `json:"allocated_at,omitempty"`
	AllocatedBy       *string    `json:"allocated_by,omitempty"`
	ActivatedCount    int64      `json:"activated_count"`
	RecycledCount     int64      `json:"recycled_count"`
	ExpiryDays        int        `json:"expiry_days"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

// GetPendingAlerts 获取待处理告警
func (s *MACService) GetPendingAlerts() ([]AlertInfo, error) {
	rows, err := s.db.Query(`
		SELECT id, alert_type, range_id, message, status, acknowledged_by, acknowledged_at, created_at
		FROM mac_alerts
		WHERE status = 'pending'
		ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	var alerts []AlertInfo
	for rows.Next() {
		var a AlertInfo
		err := rows.Scan(&a.ID, &a.AlertType, &a.RangeID, &a.Message, &a.Status, &a.AcknowledgedBy, &a.AcknowledgedAt, &a.CreatedAt)
		if err != nil {
			return nil, err
		}
		alerts = append(alerts, a)
	}
	return alerts, nil
}

type AlertInfo struct {
	ID             int64      `json:"id"`
	AlertType      string     `json:"alert_type"`
	RangeID        int64      `json:"range_id"`
	Message        string     `json:"message"`
	Status         string     `json:"status"`
	AcknowledgedBy *string    `json:"acknowledged_by,omitempty"`
	AcknowledgedAt *time.Time `json:"acknowledged_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
}

// AcknowledgeAlert 确认告警
func (s *MACService) AcknowledgeAlert(alertID int64, operator string) error {
	now := time.Now()
	_, err := s.db.Exec(`
		UPDATE mac_alerts 
		SET status = 'acknowledged', acknowledged_by = $1, acknowledged_at = $2
		WHERE id = $3
	`, operator, now, alertID)
	return err
}

// CheckTimeoutRanges 检查超期号段并生成告警
func (s *MACService) CheckTimeoutRanges() error {
	rows, err := s.db.Query(`
		SELECT id, start_mac, end_mac, allocated_at, activated_count, total_count, expiry_days
		FROM mac_ranges
		WHERE status = 'allocated'
		  AND allocated_at < NOW() - (expiry_days || ' days')::INTERVAL
		  AND activated_count < total_count / 2
	`)
	if err != nil {
		return err
	}
	defer rows.Close()
	
	for rows.Next() {
		var id int64
		var startMAC, endMAC string
		var allocatedAt time.Time
		var activatedCount, totalCount, expiryDays int64
		
		err := rows.Scan(&id, &startMAC, &endMAC, &allocatedAt, &activatedCount, &totalCount, &expiryDays)
		if err != nil {
			return err
		}
		
		rate := float64(activatedCount) / float64(totalCount) * 100
		
		// 检查是否已有告警
		var exists bool
		err = s.db.QueryRow(`
			SELECT EXISTS(SELECT 1 FROM mac_alerts WHERE range_id = $1 AND alert_type = 'timeout_pending' AND status = 'pending')
		`, id).Scan(&exists)
		if err != nil {
			return err
		}
		
		if !exists {
			message := fmt.Sprintf("号段 %s-%s 已分配 %d 天，激活率 %.1f%%，建议回收",
				startMAC, endMAC, expiryDays, rate)
			
			_, err = s.db.Exec(`
				INSERT INTO mac_alerts (alert_type, range_id, message)
				VALUES ('timeout_pending', $1, $2)
			`, id, message)
			if err != nil {
				return err
			}
		}
	}
	
	return nil
}

// ListRanges 获取所有号段列表
func (s *MACService) ListRanges() ([]RangeInfo, error) {
	rows, err := s.db.Query(`
		SELECT id, start_mac, end_mac, total_count, pms_key_configure_id, pms_order_id,
		       status, allocated_at, allocated_by, activated_count, recycled_count,
		       expiry_days, created_at, updated_at
		FROM mac_ranges
		ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ranges []RangeInfo
	for rows.Next() {
		var r RangeInfo
		err := rows.Scan(
			&r.ID, &r.StartMAC, &r.EndMAC, &r.TotalCount, &r.PMSKeyConfigureID, &r.PMSOrderID,
			&r.Status, &r.AllocatedAt, &r.AllocatedBy, &r.ActivatedCount, &r.RecycledCount,
			&r.ExpiryDays, &r.CreatedAt, &r.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		ranges = append(ranges, r)
	}
	return ranges, nil
}

// RecycleRange 回收号段
func (s *MACService) RecycleRange(rangeID int64, reason, operator string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// 更新号段状态
	_, err = tx.Exec(`
		UPDATE mac_ranges 
		SET status = 'recycled', recycled_count = total_count, updated_at = NOW()
		WHERE id = $1
	`, rangeID)
	if err != nil {
		return err
	}

	// 更新 MAC 地址状态
	_, err = tx.Exec(`
		UPDATE mac_addresses 
		SET status = 'recycled', recycled_at = NOW(), recycle_reason = $1, recycle_count = recycle_count + 1
		WHERE range_id = $2 AND status IN ('idle', 'allocated')
	`, reason, rangeID)
	if err != nil {
		return err
	}

	// 记录日志
	_, err = tx.Exec(`
		INSERT INTO mac_operation_logs (range_id, operation, operator, details)
		VALUES ($1, 'recycle', $2, $3)
	`, rangeID, operator, reason)
	if err != nil {
		return err
	}

	return tx.Commit()
}
