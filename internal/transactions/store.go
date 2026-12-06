package transaction

import (
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"
)

type Store struct {
	mu           sync.RWMutex
	transactions map[string]Transaction
}

func NewStore() *Store {
	return &Store{
		transactions: make(map[string]Transaction),
	}
}

func (s *Store) Create(req TransactionRequest) Transaction {
	transaction := Transaction{
		ID:                   uuid.NewString(),
		Type:                 req.Type,
		Amount:               req.Amount,
		SourceAccountID:      req.SourceAccountID,
		DestinationAccountID: req.DestinationAccountID,
		Description:          req.Description,
		CreatedAt:            time.Now().UTC(),
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.transactions[transaction.ID] = transaction

	return transaction
}

func (s *Store) GetAll() []Transaction {
	s.mu.RLock()

	// make a empty list
	transactions := make([]Transaction, 0, len(s.transactions))

	// loop throw the transactions
	for _, transaction := range s.transactions {
		transactions = append(transactions, transaction)
	}

	defer s.mu.RUnlock()

	sort.Slice(transactions, func(i, j int) bool {
		a := transactions[i]
		b := transactions[j]

		if !a.CreatedAt.Equal(b.CreatedAt) {
			return a.CreatedAt.After(b.CreatedAt)
		}

		return a.ID < b.ID
	})

	return transactions
}

func (s *Store) GetByID(id string) (Transaction, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	transaction, found := s.transactions[id]
	return transaction, found
}
