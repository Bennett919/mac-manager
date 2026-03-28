package models

import "time"

type MACRange struct {
	ID                 int64      `json:"id"`
	StartMAC           string     `json:"start_mac"`
	EndMAC             string     `json:"end_mac"`
	TotalCount         int64      `json:"total_count"`
	PMSKeyConfigureID  string     `json:"pms_key_configure_id,omitempty"`
	PMSOrderID         string     `json:"pms_order_id,omitempty"`
	Status             string     `json:"status"`
	AllocatedAt        *time.Time `json:"allocated_at,omitempty"`
	AllocatedBy        *string    `json:"allocated_by,omitempty"`
	ActivatedCount     int64      `json:"activated_count"`
	RecycledCount      int64      `json:"recycled_count"`
	ExpiryDays         int        `json:"expiry_days"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

type MACAddress struct {
	ID             int64      `json:"id"`
	MACAddress     string     `json:"mac_address"`
	RangeID        int64      `json:"range_id"`
	Status         string     `json:"status"`
	SN             string     `json:"sn,omitempty"`
	ActivatedAt    *time.Time `json:"activated_at,omitempty"`
	RecycledAt     *time.Time `json:"recycled_at,omitempty"`
	RecycleReason  string     `json:"recycle_reason,omitempty"`
	RecycleCount   int        `json:"recycle_count"`
	CreatedAt      time.Time  `json:"created_at"`
}

type OperationLog struct {
	ID                 int64      `json:"id"`
	RangeID            int64      `json:"range_id"`
	MACAddress         string     `json:"mac_address,omitempty"`
	Operation          string     `json:"operation"`
	PMSKeyConfigureID  string     `json:"pms_key_configure_id,omitempty"`
	PMSOrderID         string     `json:"pms_order_id,omitempty"`
	Operator           string     `json:"operator"`
	Details            string     `json:"details,omitempty"`
	CreatedAt          time.Time  `json:"created_at"`
}

type Alert struct {
	ID             int64      `json:"id"`
	AlertType      string     `json:"alert_type"`
	RangeID        int64      `json:"range_id"`
	Message        string     `json:"message"`
	Status         string     `json:"status"`
	AcknowledgedBy string     `json:"acknowledged_by,omitempty"`
	AcknowledgedAt *time.Time `json:"acknowledged_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
}
