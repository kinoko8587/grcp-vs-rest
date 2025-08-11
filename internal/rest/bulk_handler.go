package rest

import (
	"encoding/base64"
	"encoding/json"
	"net/http"

	"github.com/chenpinjung/go-grpc-rest-bench/internal/app"
)

// BulkRequest represents the REST request for bulk data processing
type BulkRequest struct {
	Data      string `json:"data"`      // Base64 encoded binary data
	Count     int32  `json:"count"`
	Operation string `json:"operation"`
}

// BulkResponse represents the REST response for bulk data processing
type BulkResponse struct {
	Processed      int32   `json:"processed"`
	Size           int64   `json:"size"`
	Checksum       string  `json:"checksum"`
	ProcessingTime float64 `json:"processing_time_ms"`
}

func (h *Handler) handleBulk(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req BulkRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Decode base64 data
	data, err := base64.StdEncoding.DecodeString(req.Data)
	if err != nil {
		http.Error(w, "Invalid base64 data", http.StatusBadRequest)
		return
	}

	// Convert to app request
	appReq := app.BulkRequest{
		Data:      data,
		Count:     req.Count,
		Operation: req.Operation,
	}

	// Process the bulk data
	result, err := h.bulkService.ProcessBulk(r.Context(), appReq)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Convert to REST response
	resp := BulkResponse{
		Processed:      result.Processed,
		Size:           result.Size,
		Checksum:       result.Checksum,
		ProcessingTime: result.ProcessingTime,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}