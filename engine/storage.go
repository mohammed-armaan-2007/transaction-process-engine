package engine

import (
	"fmt"
	"sync"
	"time"
)

// MemoryStore provides thread-safe in-memory storage for cards and transactions
// using Go maps protected by a sync.RWMutex.
type MemoryStore struct {
	mu           sync.RWMutex
	cards        map[string]*Card
	transactions map[string][]Transaction
	txSeq        uint64
}

// NewMemoryStore creates an initialized in-memory store seeded with sample cards.
func NewMemoryStore() *MemoryStore {
	store := &MemoryStore{
		cards:        make(map[string]*Card),
		transactions: make(map[string][]Transaction),
	}
	store.seedSampleCards()
	return store
}

// seedSampleCards populates the store with fictional cards required for testing.
// Only SHA-256 PIN hashes are stored; plaintext PINs are never persisted.
func (s *MemoryStore) seedSampleCards() {
	samples := []struct {
		cardNumber string
		cardHolder string
		pin        string
		balance    float64
		status     CardStatus
	}{
		{
			cardNumber: "4123456789012345",
			cardHolder: "John Doe",
			pin:        "1234",
			balance:    1000,
			status:     CardStatusActive,
		},
		{
			cardNumber: "4123456789012346",
			cardHolder: "Jane Smith",
			pin:        "5678",
			balance:    2000,
			status:     CardStatusActive,
		},
		{
			// Kept ACTIVE so tests can verify unsupported card range rejection (starts with 5).
			cardNumber: "5123456789012345",
			cardHolder: "Robert",
			pin:        "1234",
			balance:    1500,
			status:     CardStatusActive,
		},
		{
			// Sample blocked card for testing blocked-card rejection.
			cardNumber: "4123456789012347",
			cardHolder: "Alice Brown",
			pin:        "9999",
			balance:    500,
			status:     CardStatusBlocked,
		},
	}

	for _, c := range samples {
		s.cards[c.cardNumber] = &Card{
			CardNumber: c.cardNumber,
			CardHolder: c.cardHolder,
			PinHash:    HashPIN(c.pin),
			Balance:    c.balance,
			Status:     c.status,
		}
	}
}

// GetCard returns a value copy of a card if it exists in storage.
func (s *MemoryStore) GetCard(cardNumber string) (Card, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	card, ok := s.cards[cardNumber]
	if !ok {
		return Card{}, false
	}
	return *card, true
}

// GetTransactions returns a copy of the transaction history for a specific card.
func (s *MemoryStore) GetTransactions(cardNumber string) []Transaction {
	s.mu.RLock()
	defer s.mu.RUnlock()

	history := s.transactions[cardNumber]
	result := make([]Transaction, len(history))
	copy(result, history)
	return result
}

// nextTransactionIDLocked generates a unique transaction ID.
// Caller must hold s.mu.Lock().
func (s *MemoryStore) nextTransactionIDLocked() string {
	s.txSeq++
	return fmt.Sprintf("TXN-%d-%06d", time.Now().UTC().UnixNano(), s.txSeq)
}

// recordTransactionLocked appends a transaction record without any PIN data.
// Caller must hold s.mu.Lock().
func (s *MemoryStore) recordTransactionLocked(cardNumber, txType string, amount float64, status string) {
	tx := Transaction{
		TransactionID: s.nextTransactionIDLocked(),
		CardNumber:    cardNumber,
		Type:          txType,
		Amount:        amount,
		Status:        status,
		Timestamp:     time.Now().UTC(),
	}
	s.transactions[cardNumber] = append(s.transactions[cardNumber], tx)
}
