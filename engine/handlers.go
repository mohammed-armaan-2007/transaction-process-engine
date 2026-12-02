package engine

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
)

const maxRequestBodyBytes = 1 << 20 // 1 MB

// Handler exposes HTTP endpoints for the Transaction Processing Engine.
type Handler struct {
	engine *Engine
	store  *MemoryStore
}

// NewHandler creates a new HTTP Handler wired to the given Engine and MemoryStore.
func NewHandler(engine *Engine, store *MemoryStore) *Handler {
	return &Handler{
		engine: engine,
		store:  store,
	}
}

// Routes builds and returns the HTTP router with all API endpoints registered.
func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", h.handleRoot)
	mux.HandleFunc("POST /api/transaction", h.handleTransaction)
	mux.HandleFunc("GET /api/card/balance/{cardNumber}", h.handleGetBalance)
	mux.HandleFunc("GET /api/card/balance/", h.handleMissingCardNumber)
	mux.HandleFunc("GET /api/card/transactions/{cardNumber}", h.handleGetTransactions)
	mux.HandleFunc("GET /api/card/transactions/", h.handleMissingCardNumber)
	return mux
}

func (h *Handler) handleRoot(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"service": "Transaction Processing Engine",
		"status":  "RUNNING",
		"endpoints": []string{
			"POST /api/transaction",
			"GET /api/card/balance/{cardNumber}",
			"GET /api/card/transactions/{cardNumber}",
		},
	})
}

func writeJSON(w http.ResponseWriter, statusCode int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(payload)
}

func (h *Handler) handleMissingCardNumber(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusBadRequest, TransactionResponse{
		Status:   TxStatusFailed,
		RespCode: RespCodeInvalidCard,
		Message:  "Card number is required",
	})
}

func (h *Handler) handleTransaction(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)
	defer r.Body.Close()

	var req TransactionRequest
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, TransactionResponse{
			Status:   TxStatusFailed,
			RespCode: RespCodeValidationError,
			Message:  "Invalid JSON request body",
		})
		return
	}

	// Reject requests containing extra trailing tokens after the JSON object.
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		writeJSON(w, http.StatusBadRequest, TransactionResponse{
			Status:   TxStatusFailed,
			RespCode: RespCodeValidationError,
			Message:  "Invalid JSON request body",
		})
		return
	}

	resp, statusCode := h.engine.ProcessTransaction(req)
	writeJSON(w, statusCode, resp)
}

func (h *Handler) handleGetBalance(w http.ResponseWriter, r *http.Request) {
	cardNumber := strings.TrimSpace(r.PathValue("cardNumber"))
	if cardNumber == "" {
		h.handleMissingCardNumber(w, r)
		return
	}

	card, exists := h.store.GetCard(cardNumber)
	if !exists {
		writeJSON(w, http.StatusNotFound, TransactionResponse{
			Status:   TxStatusFailed,
			RespCode: RespCodeInvalidCard,
			Message:  "Invalid card",
		})
		return
	}

	writeJSON(w, http.StatusOK, BalanceResponse{
		CardNumber: card.CardNumber,
		CardHolder: card.CardHolder,
		Balance:    card.Balance,
		Status:     card.Status,
	})
}

func (h *Handler) handleGetTransactions(w http.ResponseWriter, r *http.Request) {
	cardNumber := strings.TrimSpace(r.PathValue("cardNumber"))
	if cardNumber == "" {
		h.handleMissingCardNumber(w, r)
		return
	}

	if _, exists := h.store.GetCard(cardNumber); !exists {
		writeJSON(w, http.StatusNotFound, TransactionResponse{
			Status:   TxStatusFailed,
			RespCode: RespCodeInvalidCard,
			Message:  "Invalid card",
		})
		return
	}

	txs := h.store.GetTransactions(cardNumber)
	writeJSON(w, http.StatusOK, TransactionHistoryResponse{
		CardNumber:   cardNumber,
		Transactions: txs,
	})
}
