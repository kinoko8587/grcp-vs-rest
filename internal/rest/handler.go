package rest

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/chenpinjung/go-grpc-rest-bench/internal/app"
)

type Handler struct {
	pingService *app.PingService
	echoService *app.EchoService
	itemService *app.ItemService
	bulkService *app.BulkService
}

func NewHandler(pingService *app.PingService, echoService *app.EchoService, itemService *app.ItemService, bulkService *app.BulkService) *Handler {
	return &Handler{
		pingService: pingService,
		echoService: echoService,
		itemService: itemService,
		bulkService: bulkService,
	}
}

type PingRequest struct {
	Timestamp int64 `json:"timestamp"`
}

type PingResponse struct {
	Timestamp int64  `json:"timestamp"`
	Message   string `json:"message"`
}

type EchoRequest struct {
	Message string   `json:"message"`
	Number  int32    `json:"number"`
	Items   []string `json:"items"`
}

type EchoResponse struct {
	Message string   `json:"message"`
	Number  int32    `json:"number"`
	Items   []string `json:"items"`
}

type CreateItemRequest struct {
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
}

type UpdateItemRequest struct {
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
}

type ListItemsResponse struct {
	Items      []*app.Item `json:"items"`
	TotalCount int         `json:"total_count"`
	Page       int         `json:"page"`
	PageSize   int         `json:"page_size"`
}

func (h *Handler) RegisterRoutes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/ping", h.handlePing)
	mux.HandleFunc("/v1/echo", h.handleEcho)
	mux.HandleFunc("/v1/items", h.handleItems)
	mux.HandleFunc("/v1/items/", h.handleItemByID)
	mux.HandleFunc("/v1/bulk", h.handleBulk)
	return mux
}

func (h *Handler) handlePing(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// For GET request, use current timestamp
	timestamp := time.Now().UnixNano()
	
	respTimestamp, message, err := h.pingService.Ping(r.Context(), timestamp)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	resp := PingResponse{
		Timestamp: respTimestamp,
		Message:   message,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (h *Handler) handleEcho(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req EchoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	echoData := app.EchoData{
		Message: req.Message,
		Number:  req.Number,
		Items:   req.Items,
	}

	result, err := h.echoService.Echo(r.Context(), echoData)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	resp := EchoResponse{
		Message: result.Message,
		Number:  result.Number,
		Items:   result.Items,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}