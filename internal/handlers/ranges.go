package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/bennett/mac-manager/internal/services"
	"github.com/gorilla/mux"
)

type RangeHandler struct {
	service *services.MACService
}

func NewRangeHandler(db *sql.DB) *RangeHandler {
	return &RangeHandler{service: services.NewMACService(db)}
}

type ImportRequest struct {
	StartMAC          string `json:"start_mac"`
	EndMAC            string `json:"end_mac"`
	PMSKeyConfigureID string `json:"pms_key_configure_id"`
	PMSOrderID        string `json:"pms_order_id"`
}

type ImportResponse struct {
	RangeID    int64  `json:"range_id"`
	StartMAC   string `json:"start_mac"`
	EndMAC     string `json:"end_mac"`
	TotalCount int64  `json:"total_count"`
	Status     string `json:"status"`
}

func (h *RangeHandler) List(w http.ResponseWriter, r *http.Request) {
	ranges, err := h.service.ListRanges()
	if err != nil {
		http.Error(w, `{"error": "`+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(ranges)
}

func (h *RangeHandler) Import(w http.ResponseWriter, r *http.Request) {
	var req ImportRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error": "Invalid request body"}`, http.StatusBadRequest)
		return
	}

	if !services.IsValidMAC(req.StartMAC) || !services.IsValidMAC(req.EndMAC) {
		http.Error(w, `{"error": "Invalid MAC format"}`, http.StatusBadRequest)
		return
	}

	rangeID, err := h.service.CreateRange(req.StartMAC, req.EndMAC, req.PMSKeyConfigureID, req.PMSOrderID)
	if err != nil {
		http.Error(w, `{"error": "`+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}

	go func() {
		if err := h.service.BatchInsertMACs(rangeID, req.StartMAC, req.EndMAC, 10000); err != nil {
			// 记录错误日志
			return
		}
	}()

	resp := ImportResponse{
		RangeID:    rangeID,
		StartMAC:   req.StartMAC,
		EndMAC:     req.EndMAC,
		TotalCount: (func() int64 {
			c, _ := services.CalculateMACCount(req.StartMAC, req.EndMAC)
			return c
		})(),
		Status: "idle",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

type BindRequest struct {
	PMSKeyConfigureID string `json:"pms_key_configure_id"`
	PMSOrderID        string `json:"pms_order_id"`
	AllocatedBy       string `json:"allocated_by"`
	ExpiryDays        int    `json:"expiry_days"`
}

func (h *RangeHandler) Bind(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	rangeID, err := strconv.ParseInt(vars["range_id"], 10, 64)
	if err != nil {
		http.Error(w, `{"error": "Invalid range_id"}`, http.StatusBadRequest)
		return
	}

	var req BindRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error": "Invalid request body"}`, http.StatusBadRequest)
		return
	}

	if req.AllocatedBy == "" {
		http.Error(w, `{"error": "allocated_by is required"}`, http.StatusBadRequest)
		return
	}

	if req.ExpiryDays <= 0 {
		req.ExpiryDays = 30
	}

	if err := h.service.BindRange(rangeID, req.PMSKeyConfigureID, req.PMSOrderID, req.AllocatedBy, req.ExpiryDays); err != nil {
		http.Error(w, `{"error": "`+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"range_id": rangeID,
		"status":   "allocated",
	})
}

func (h *RangeHandler) Get(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	rangeID, err := strconv.ParseInt(vars["range_id"], 10, 64)
	if err != nil {
		http.Error(w, `{"error": "Invalid range_id"}`, http.StatusBadRequest)
		return
	}

	rangeInfo, err := h.service.GetRange(rangeID)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, `{"error": "Range not found"}`, http.StatusNotFound)
			return
		}
		http.Error(w, `{"error": "`+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(rangeInfo)
}

type RecycleRequest struct {
	RecycleReason string `json:"recycle_reason"`
	Operator      string `json:"operator"`
}

func (h *RangeHandler) Recycle(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	rangeID, err := strconv.ParseInt(vars["range_id"], 10, 64)
	if err != nil {
		http.Error(w, `{"error": "Invalid range_id"}`, http.StatusBadRequest)
		return
	}

	var req RecycleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error": "Invalid request body"}`, http.StatusBadRequest)
		return
	}

	if req.Operator == "" {
		http.Error(w, `{"error": "operator is required"}`, http.StatusBadRequest)
		return
	}

	if err := h.service.RecycleRange(rangeID, req.RecycleReason, req.Operator); err != nil {
		http.Error(w, `{"error": "`+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"range_id": rangeID,
		"status":   "recycled",
	})
}
