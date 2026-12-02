package engine

import "time"

// CardStatus represents whether a payment card is active or blocked.
type CardStatus string

const (
	CardStatusActive  CardStatus = "ACTIVE"
	CardStatusBlocked CardStatus = "BLOCKED"
)

// Supported transaction types.
const (
	TxTypeWithdraw = "withdraw"
	TxTypeTopUp    = "topup"
)

// Transaction outcome statuses.
const (
	TxStatusSuccess = "SUCCESS"
	TxStatusFailed  = "FAILED"
)

// Standard response codes used by the transaction engine.
const (
	RespCodeSuccess             = "00"
	RespCodeValidationError     = "01"
	RespCodeInvalidCard         = "05"
	RespCodeInvalidPIN          = "06"
	RespCodeCardBlocked         = "07"
	RespCodeInsufficientBalance = "99"
)

// Card represents a payment card stored in memory.
// PinHash is tagged with json:"-" so it is never serialized in any API response.
type Card struct {
	CardNumber string     `json:"cardNumber"`
	CardHolder string     `json:"cardHolder"`
	PinHash    string     `json:"-"`
	Balance    float64    `json:"balance"`
	Status     CardStatus `json:"status"`
}

// Transaction represents a single recorded transaction attempt (success or failure).
// It intentionally contains no PIN or PIN hash fields.
type Transaction struct {
	TransactionID string    `json:"transactionId"`
	CardNumber    string    `json:"cardNumber"`
	Type          string    `json:"type"`
	Amount        float64   `json:"amount"`
	Status        string    `json:"status"`
	Timestamp     time.Time `json:"timestamp"`
}

// TransactionRequest represents the JSON payload for POST /api/transaction.
type TransactionRequest struct {
	CardNumber string  `json:"cardNumber"`
	PIN        string  `json:"pin"`
	Type       string  `json:"type"`
	Amount     float64 `json:"amount"`
}

// TransactionResponse represents the JSON payload returned by POST /api/transaction.
// Balance is a pointer so a zero balance (0) is still returned on SUCCESS, while omitted on FAILED.
type TransactionResponse struct {
	Status   string   `json:"status"`
	RespCode string   `json:"respCode"`
	Balance  *float64 `json:"balance,omitempty"`
	Message  string   `json:"message,omitempty"`
}

// BalanceResponse represents the JSON payload returned by GET /api/card/balance/{cardNumber}.
type BalanceResponse struct {
	CardNumber string     `json:"cardNumber"`
	CardHolder string     `json:"cardHolder"`
	Balance    float64    `json:"balance"`
	Status     CardStatus `json:"status"`
}

// TransactionHistoryResponse represents the JSON payload returned by GET /api/card/transactions/{cardNumber}.
type TransactionHistoryResponse struct {
	CardNumber   string        `json:"cardNumber"`
	Transactions []Transaction `json:"transactions"`
}
