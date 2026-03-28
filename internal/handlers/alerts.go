package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/bennett/mac-manager/internal/services"
	"github.com/gorilla/mux"
)

type AlertHandler struct {
	service *services.MACService
}

func NewAlertHandler(db *sql.DB) *AlertHandler {
	return &AlertHandler{service: services.NewMACService(db)}
}

func (h *AlertHandler) List(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	if status == "" {
		status = "pending"
	}

	alerts, err := h.service.GetPendingAlerts()
	if err != nil {
		http.Error(w, `{"error": "`+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"alerts": alerts,
	})
}

type AcknowledgeRequest struct {
	AcknowledgedBy string `json:"acknowledged_by"`
}

func (h *AlertHandler) Acknowledge(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	alertID, err := strconv.ParseInt(vars["alert_id"], 10, 64)
	if err != nil {
		http.Error(w, `{"error": "Invalid alert_id"}`, http.StatusBadRequest)
		return
	}

	var req AcknowledgeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error": "Invalid request body"}`, http.StatusBadRequest)
		return
	}

	if req.AcknowledgedBy == "" {
		http.Error(w, `{"error": "acknowledged_by is required"}`, http.StatusBadRequest)
		return
	}

	if err := h.service.AcknowledgeAlert(alertID, req.AcknowledgedBy); err != nil {
		http.Error(w, `{"error": "`+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"alert_id": alertID,
		"status":   "acknowledged",
	})
}
