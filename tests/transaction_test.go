package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"go-transaction-engine/engine"
)

func setupTestServer() (*engine.MemoryStore, *engine.Engine, http.Handler) {
	store := engine.NewMemoryStore()
	txEngine := engine.NewEngine(store)
	handler := engine.NewHandler(txEngine, store)
	return store, txEngine, handler.Routes()
}

func doJSONRequest(t *testing.T, router http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func decodeTxResponse(t *testing.T, rec *httptest.ResponseRecorder) engine.TransactionResponse {
	t.Helper()
	var resp engine.TransactionResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode transaction response: %v; body=%s", err, rec.Body.String())
	}
	return resp
}

// Root health/info endpoint
func TestRootEndpoint(t *testing.T) {
	_, _, router := setupTestServer()

	rec := doJSONRequest(t, router, http.MethodGet, "/", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200 on /, got %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "Transaction Processing Engine") {
		t.Fatalf("unexpected root response: %s", rec.Body.String())
	}

	// Unknown routes must still return 404
	notFound := doJSONRequest(t, router, http.MethodGet, "/unknown", "")
	if notFound.Code != http.StatusNotFound {
		t.Fatalf("expected status 404 on /unknown, got %d", notFound.Code)
	}
}

// 1. Successful withdrawal
func TestSuccessfulWithdrawal(t *testing.T) {
	_, _, router := setupTestServer()

	rec := doJSONRequest(t, router, http.MethodPost, "/api/transaction", `{
		"cardNumber": "4123456789012345",
		"pin": "1234",
		"type": "withdraw",
		"amount": 200
	}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d; body=%s", rec.Code, rec.Body.String())
	}

	resp := decodeTxResponse(t, rec)
	if resp.Status != "SUCCESS" || resp.RespCode != "00" {
		t.Fatalf("unexpected response status/code: %+v", resp)
	}
	if resp.Balance == nil || *resp.Balance != 800 {
		t.Fatalf("expected balance 800, got %v", resp.Balance)
	}
}

// 2. Successful top-up
func TestSuccessfulTopUp(t *testing.T) {
	_, _, router := setupTestServer()

	rec := doJSONRequest(t, router, http.MethodPost, "/api/transaction", `{
		"cardNumber": "4123456789012346",
		"pin": "5678",
		"type": "topup",
		"amount": 500
	}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d; body=%s", rec.Code, rec.Body.String())
	}

	resp := decodeTxResponse(t, rec)
	if resp.Status != "SUCCESS" || resp.RespCode != "00" {
		t.Fatalf("unexpected response status/code: %+v", resp)
	}
	if resp.Balance == nil || *resp.Balance != 2500 {
		t.Fatalf("expected balance 2500, got %v", resp.Balance)
	}
}

// 3. Invalid card & unsupported card range
func TestInvalidCardAndUnsupportedRange(t *testing.T) {
	_, _, router := setupTestServer()

	// Non-existent card
	rec := doJSONRequest(t, router, http.MethodPost, "/api/transaction", `{
		"cardNumber": "4999999999999999",
		"pin": "1234",
		"type": "withdraw",
		"amount": 100
	}`)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status 404 for unknown card, got %d", rec.Code)
	}
	resp := decodeTxResponse(t, rec)
	if resp.Status != "FAILED" || resp.RespCode != "05" || resp.Message != "Invalid card" {
		t.Fatalf("unexpected invalid card response: %+v", resp)
	}

	// Third sample card (5123456789012345) tests unsupported card range rejection
	recRange := doJSONRequest(t, router, http.MethodPost, "/api/transaction", `{
		"cardNumber": "5123456789012345",
		"pin": "1234",
		"type": "withdraw",
		"amount": 100
	}`)
	if recRange.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400 for unsupported range, got %d", recRange.Code)
	}
	respRange := decodeTxResponse(t, recRange)
	if respRange.Status != "FAILED" || respRange.RespCode != "05" || respRange.Message != "Unsupported card range" {
		t.Fatalf("unexpected unsupported range response: %+v", respRange)
	}
}

// 4. Invalid PIN
func TestInvalidPIN(t *testing.T) {
	_, _, router := setupTestServer()

	submittedPIN := "9876"
	rec := doJSONRequest(t, router, http.MethodPost, "/api/transaction", `{
		"cardNumber": "4123456789012345",
		"pin": "9876",
		"type": "withdraw",
		"amount": 100
	}`)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", rec.Code)
	}
	if strings.Contains(rec.Body.String(), submittedPIN) {
		t.Fatalf("response must never expose submitted PIN")
	}

	resp := decodeTxResponse(t, rec)
	if resp.Status != "FAILED" || resp.RespCode != "06" || resp.Message != "Invalid PIN" {
		t.Fatalf("unexpected invalid PIN response: %+v", resp)
	}
}

// 5. Blocked card
func TestBlockedCard(t *testing.T) {
	_, _, router := setupTestServer()

	rec := doJSONRequest(t, router, http.MethodPost, "/api/transaction", `{
		"cardNumber": "4123456789012347",
		"pin": "9999",
		"type": "withdraw",
		"amount": 100
	}`)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected status 403, got %d", rec.Code)
	}
	resp := decodeTxResponse(t, rec)
	if resp.Status != "FAILED" || resp.RespCode != "07" || resp.Message != "Card is blocked" {
		t.Fatalf("unexpected blocked card response: %+v", resp)
	}
}

// 6. Insufficient balance
func TestInsufficientBalance(t *testing.T) {
	_, _, router := setupTestServer()

	rec := doJSONRequest(t, router, http.MethodPost, "/api/transaction", `{
		"cardNumber": "4123456789012345",
		"pin": "1234",
		"type": "withdraw",
		"amount": 5000
	}`)

	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected status 422, got %d", rec.Code)
	}
	resp := decodeTxResponse(t, rec)
	if resp.Status != "FAILED" || resp.RespCode != "99" || resp.Message != "Insufficient balance" {
		t.Fatalf("unexpected insufficient balance response: %+v", resp)
	}
}

// 7. Unsupported transaction type
func TestUnsupportedTransactionType(t *testing.T) {
	_, _, router := setupTestServer()

	rec := doJSONRequest(t, router, http.MethodPost, "/api/transaction", `{
		"cardNumber": "4123456789012345",
		"pin": "1234",
		"type": "transfer",
		"amount": 100
	}`)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rec.Code)
	}
	resp := decodeTxResponse(t, rec)
	if resp.Status != "FAILED" || resp.RespCode != "01" {
		t.Fatalf("unexpected response: %+v", resp)
	}
}

// 8. Zero amount
func TestZeroAmount(t *testing.T) {
	_, _, router := setupTestServer()

	rec := doJSONRequest(t, router, http.MethodPost, "/api/transaction", `{
		"cardNumber": "4123456789012345",
		"pin": "1234",
		"type": "withdraw",
		"amount": 0
	}`)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rec.Code)
	}
	resp := decodeTxResponse(t, rec)
	if resp.Status != "FAILED" || resp.RespCode != "01" {
		t.Fatalf("unexpected response: %+v", resp)
	}
}

// 9. Negative amount
func TestNegativeAmount(t *testing.T) {
	_, _, router := setupTestServer()

	rec := doJSONRequest(t, router, http.MethodPost, "/api/transaction", `{
		"cardNumber": "4123456789012345",
		"pin": "1234",
		"type": "topup",
		"amount": -50
	}`)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rec.Code)
	}
	resp := decodeTxResponse(t, rec)
	if resp.Status != "FAILED" || resp.RespCode != "01" {
		t.Fatalf("unexpected response: %+v", resp)
	}
}

// 10. Missing card number
func TestMissingCardNumber(t *testing.T) {
	_, _, router := setupTestServer()

	rec := doJSONRequest(t, router, http.MethodPost, "/api/transaction", `{
		"pin": "1234",
		"type": "withdraw",
		"amount": 100
	}`)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rec.Code)
	}
	resp := decodeTxResponse(t, rec)
	if resp.Status != "FAILED" || resp.RespCode != "01" {
		t.Fatalf("unexpected response: %+v", resp)
	}
}

// 11. Missing PIN
func TestMissingPIN(t *testing.T) {
	_, _, router := setupTestServer()

	rec := doJSONRequest(t, router, http.MethodPost, "/api/transaction", `{
		"cardNumber": "4123456789012345",
		"type": "withdraw",
		"amount": 100
	}`)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rec.Code)
	}
	resp := decodeTxResponse(t, rec)
	if resp.Status != "FAILED" || resp.RespCode != "01" {
		t.Fatalf("unexpected response: %+v", resp)
	}
}

// Invalid JSON payload
func TestInvalidJSON(t *testing.T) {
	_, _, router := setupTestServer()

	rec := doJSONRequest(t, router, http.MethodPost, "/api/transaction", `{"cardNumber": "4123456789012345",`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rec.Code)
	}
	resp := decodeTxResponse(t, rec)
	if resp.Status != "FAILED" || resp.RespCode != "01" || resp.Message != "Invalid JSON request body" {
		t.Fatalf("unexpected response: %+v", resp)
	}
}

// 12. Correct balance update (including balance API and zero-balance serialization)
func TestCorrectBalanceUpdate(t *testing.T) {
	_, _, router := setupTestServer()

	// Withdraw 250 -> 750
	rec1 := doJSONRequest(t, router, http.MethodPost, "/api/transaction", `{
		"cardNumber": "4123456789012345",
		"pin": "1234",
		"type": "withdraw",
		"amount": 250
	}`)
	if rec1.Code != http.StatusOK {
		t.Fatalf("withdraw failed: %s", rec1.Body.String())
	}

	// Top up 150 -> 900
	rec2 := doJSONRequest(t, router, http.MethodPost, "/api/transaction", `{
		"cardNumber": "4123456789012345",
		"pin": "1234",
		"type": "topup",
		"amount": 150
	}`)
	if rec2.Code != http.StatusOK {
		t.Fatalf("topup failed: %s", rec2.Body.String())
	}

	// Withdraw remaining 900 -> 0 (verify JSON contains "balance":0)
	rec3 := doJSONRequest(t, router, http.MethodPost, "/api/transaction", `{
		"cardNumber": "4123456789012345",
		"pin": "1234",
		"type": "withdraw",
		"amount": 900
	}`)
	if rec3.Code != http.StatusOK {
		t.Fatalf("withdraw to zero failed: %s", rec3.Body.String())
	}
	if !bytes.Contains(rec3.Body.Bytes(), []byte(`"balance":0`)) {
		t.Fatalf("expected zero balance field in JSON response, got: %s", rec3.Body.String())
	}

	// Verify GET /api/card/balance/{cardNumber}
	balRec := doJSONRequest(t, router, http.MethodGet, "/api/card/balance/4123456789012345", "")
	if balRec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", balRec.Code)
	}
	if strings.Contains(balRec.Body.String(), "pin") || strings.Contains(balRec.Body.String(), "Pin") {
		t.Fatalf("balance response must never expose PIN info: %s", balRec.Body.String())
	}

	var balResp engine.BalanceResponse
	if err := json.Unmarshal(balRec.Body.Bytes(), &balResp); err != nil {
		t.Fatalf("failed to decode balance response: %v", err)
	}
	if balResp.Balance != 0 || balResp.CardNumber != "4123456789012345" || balResp.CardHolder != "John Doe" {
		t.Fatalf("unexpected balance response: %+v", balResp)
	}

	// Verify invalid card on balance endpoint
	badBalRec := doJSONRequest(t, router, http.MethodGet, "/api/card/balance/9999999999999999", "")
	if badBalRec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for unknown card balance, got %d", badBalRec.Code)
	}
}

// 13. Transaction history (card isolation & no PIN exposure)
func TestTransactionHistory(t *testing.T) {
	_, _, router := setupTestServer()

	// Perform transactions on two different cards
	doJSONRequest(t, router, http.MethodPost, "/api/transaction", `{
		"cardNumber": "4123456789012345",
		"pin": "1234",
		"type": "withdraw",
		"amount": 100
	}`)
	doJSONRequest(t, router, http.MethodPost, "/api/transaction", `{
		"cardNumber": "4123456789012346",
		"pin": "5678",
		"type": "topup",
		"amount": 300
	}`)

	rec := doJSONRequest(t, router, http.MethodGet, "/api/card/transactions/4123456789012345", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
	rawBody := rec.Body.String()
	if strings.Contains(rawBody, engine.HashPIN("1234")) || strings.Contains(strings.ToLower(rawBody), "pin") {
		t.Fatalf("transaction history must never expose PIN or PIN hash: %s", rawBody)
	}

	var histResp engine.TransactionHistoryResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &histResp); err != nil {
		t.Fatalf("failed to decode history response: %v", err)
	}
	if len(histResp.Transactions) != 1 {
		t.Fatalf("expected 1 transaction for card 4123456789012345, got %d", len(histResp.Transactions))
	}
	tx := histResp.Transactions[0]
	if tx.TransactionID == "" || tx.CardNumber != "4123456789012345" || tx.Type != "withdraw" || tx.Amount != 100 || tx.Status != "SUCCESS" || tx.Timestamp.IsZero() {
		t.Fatalf("unexpected transaction record: %+v", tx)
	}
}

// 14. Failed transaction logging
func TestFailedTransactionLogging(t *testing.T) {
	store, _, router := setupTestServer()

	// Wrong PIN on existing card
	doJSONRequest(t, router, http.MethodPost, "/api/transaction", `{
		"cardNumber": "4123456789012345",
		"pin": "0000",
		"type": "withdraw",
		"amount": 50
	}`)
	// Insufficient balance on existing card
	doJSONRequest(t, router, http.MethodPost, "/api/transaction", `{
		"cardNumber": "4123456789012345",
		"pin": "1234",
		"type": "withdraw",
		"amount": 5000
	}`)
	// Unknown card (card number still provided -> logged in memory)
	doJSONRequest(t, router, http.MethodPost, "/api/transaction", `{
		"cardNumber": "4999999999999999",
		"pin": "1234",
		"type": "withdraw",
		"amount": 50
	}`)

	rec := doJSONRequest(t, router, http.MethodGet, "/api/card/transactions/4123456789012345", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var histResp engine.TransactionHistoryResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &histResp); err != nil {
		t.Fatalf("decode error: %v", err)
	}
	if len(histResp.Transactions) != 2 {
		t.Fatalf("expected 2 failed transactions for card 4123456789012345, got %d", len(histResp.Transactions))
	}
	for _, tx := range histResp.Transactions {
		if tx.Status != "FAILED" {
			t.Fatalf("expected FAILED status, got %s", tx.Status)
		}
	}

	unknownTxs := store.GetTransactions("4999999999999999")
	if len(unknownTxs) != 1 || unknownTxs[0].Status != "FAILED" {
		t.Fatalf("expected failed transaction logged for provided unknown card number, got %+v", unknownTxs)
	}
}

// 15. SHA-256 PIN verification
func TestSHA256PINVerification(t *testing.T) {
	hash := engine.HashPIN("1234")
	// SHA-256("1234") in lowercase hex
	expected := "03ac674216f3e15c761ee1a5e255f067953623c8b388b4459e13f978d7c846f4"
	if hash != expected {
		t.Fatalf("expected SHA-256 hash %s, got %s", expected, hash)
	}
	if !engine.VerifyPIN("1234", hash) {
		t.Fatalf("expected VerifyPIN to return true for matching PIN")
	}
	if engine.VerifyPIN("5678", hash) {
		t.Fatalf("expected VerifyPIN to return false for mismatched PIN")
	}
	if engine.VerifyPIN("", hash) {
		t.Fatalf("expected VerifyPIN to return false for empty PIN")
	}
}

// 16. Concurrent transaction safety
func TestConcurrentTransactionSafety(t *testing.T) {
	store, txEngine, _ := setupTestServer()

	// Card 4123456789012345 starts with balance 1000.
	// Launch 20 concurrent withdrawals of 100 each:
	// exactly 10 must succeed and 10 must fail with Insufficient balance, leaving balance 0.
	const workers = 20
	var wg sync.WaitGroup
	wg.Add(workers)

	var mu sync.Mutex
	successCount := 0
	failCount := 0

	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			resp, _ := txEngine.ProcessTransaction(engine.TransactionRequest{
				CardNumber: "4123456789012345",
				PIN:        "1234",
				Type:       "withdraw",
				Amount:     100,
			})
			mu.Lock()
			if resp.Status == engine.TxStatusSuccess {
				successCount++
			} else if resp.RespCode == engine.RespCodeInsufficientBalance {
				failCount++
			}
			mu.Unlock()
		}()
	}

	wg.Wait()

	if successCount != 10 || failCount != 10 {
		t.Fatalf("expected 10 successes and 10 insufficient-balance failures, got %d successes and %d failures", successCount, failCount)
	}

	card, ok := store.GetCard("4123456789012345")
	if !ok {
		t.Fatalf("expected card to exist")
	}
	if card.Balance != 0 {
		t.Fatalf("expected final balance 0, got %v", card.Balance)
	}

	txs := store.GetTransactions("4123456789012345")
	if len(txs) != workers {
		t.Fatalf("expected %d logged transactions, got %d", workers, len(txs))
	}

	seenIDs := make(map[string]bool)
	for _, tx := range txs {
		if seenIDs[tx.TransactionID] {
			t.Fatalf("duplicate transaction ID generated: %s", tx.TransactionID)
		}
		seenIDs[tx.TransactionID] = true
	}
}
