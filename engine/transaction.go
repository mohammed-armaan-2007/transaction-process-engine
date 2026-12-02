package engine

import (
	"math"
	"net/http"
	"strings"
)

// Engine processes card transactions and queries against the in-memory store.
type Engine struct {
	store *MemoryStore
}

// NewEngine creates a new transaction Engine backed by the given MemoryStore.
func NewEngine(store *MemoryStore) *Engine {
	return &Engine{store: store}
}

// IsSupportedCardRange checks whether a card number falls within the supported
// card range (cards starting with "4"). Cards in other ranges (such as "5...")
// are rejected as unsupported.
func IsSupportedCardRange(cardNumber string) bool {
	return strings.HasPrefix(cardNumber, "4")
}

// roundToTwoDecimals keeps currency balances free of binary floating-point drift.
func roundToTwoDecimals(val float64) float64 {
	return math.Round(val*100) / 100
}

// ProcessTransaction validates and executes a withdrawal or top-up atomically.
// It returns the API response payload and the appropriate HTTP status code.
func (e *Engine) ProcessTransaction(req TransactionRequest) (TransactionResponse, int) {
	cardNumber := strings.TrimSpace(req.CardNumber)
	txType := strings.TrimSpace(req.Type)

	if cardNumber == "" {
		return TransactionResponse{
			Status:   TxStatusFailed,
			RespCode: RespCodeValidationError,
			Message:  "Card number is required",
		}, http.StatusBadRequest
	}

	e.store.mu.Lock()
	defer e.store.mu.Unlock()

	failAndLog := func(httpStatus int, respCode, message string) (TransactionResponse, int) {
		e.store.recordTransactionLocked(cardNumber, txType, req.Amount, TxStatusFailed)
		return TransactionResponse{
			Status:   TxStatusFailed,
			RespCode: respCode,
			Message:  message,
		}, httpStatus
	}

	if strings.TrimSpace(req.PIN) == "" {
		return failAndLog(http.StatusBadRequest, RespCodeValidationError, "PIN is required")
	}

	if math.IsNaN(req.Amount) || math.IsInf(req.Amount, 0) || req.Amount <= 0 {
		return failAndLog(http.StatusBadRequest, RespCodeValidationError, "Amount must be greater than zero")
	}

	if txType != TxTypeWithdraw && txType != TxTypeTopUp {
		return failAndLog(http.StatusBadRequest, RespCodeValidationError, "Unsupported transaction type; must be withdraw or topup")
	}

	card, exists := e.store.cards[cardNumber]
	if !exists {
		return failAndLog(http.StatusNotFound, RespCodeInvalidCard, "Invalid card")
	}

	if !IsSupportedCardRange(card.CardNumber) {
		return failAndLog(http.StatusBadRequest, RespCodeInvalidCard, "Unsupported card range")
	}

	if card.Status != CardStatusActive {
		return failAndLog(http.StatusForbidden, RespCodeCardBlocked, "Card is blocked")
	}

	if !VerifyPIN(req.PIN, card.PinHash) {
		return failAndLog(http.StatusUnauthorized, RespCodeInvalidPIN, "Invalid PIN")
	}

	switch txType {
	case TxTypeWithdraw:
		if req.Amount > card.Balance {
			return failAndLog(http.StatusUnprocessableEntity, RespCodeInsufficientBalance, "Insufficient balance")
		}
		card.Balance = roundToTwoDecimals(card.Balance - req.Amount)
	case TxTypeTopUp:
		card.Balance = roundToTwoDecimals(card.Balance + req.Amount)
	}

	e.store.recordTransactionLocked(cardNumber, txType, req.Amount, TxStatusSuccess)
	updatedBalance := card.Balance

	return TransactionResponse{
		Status:   TxStatusSuccess,
		RespCode: RespCodeSuccess,
		Balance:  &updatedBalance,
	}, http.StatusOK
}
