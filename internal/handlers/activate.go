package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"github.com/bennett/mac-manager/internal/services"
)

type ActivateHandler struct {
	service *services.MACService
}

func NewActivateHandler(db *sql.DB) *ActivateHandler {
	return &ActivateHandler{service: services.NewMACService(db)}
}

type ActivateRequest struct {
	MACAddress string `json:"mac_address"`
	SN         string `json:"sn"`
	BurnTime   string `json:"burn_time,omitempty"`
}

type ActivateResponse struct {
	Success     bool   `json:"success"`
	MACAddress  string `json:"mac_address"`
	ActivatedAt string `json:"activated_at"`
}

func (h *ActivateHandler) Activate(w http.ResponseWriter, r *http.Request) {
	var req ActivateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error": "Invalid request body"}`, http.StatusBadRequest)
		return
	}

	if !services.IsValidMAC(req.MACAddress) {
		http.Error(w, `{"error": "Invalid MAC format"}`, http.StatusBadRequest)
		return
	}

	if req.SN == "" {
		http.Error(w, `{"error": "SN is required"}`, http.StatusBadRequest)
		return
	}

	if err := h.service.ActivateMAC(req.MACAddress, req.SN); err != nil {
		http.Error(w, `{"error": "`+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(ActivateResponse{
		Success:     true,
		MACAddress:  req.MACAddress,
		ActivatedAt: "now",
	})
}
