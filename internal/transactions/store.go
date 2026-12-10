package transaction

import (
	"errors"
	"math"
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

func (s *Store) Create(req TransactionRequest, openingBalance int64) (Transaction, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if req.Type == Expense || req.Type == Transfer {
		var impact int64
		var err error

		for _, transaction := range s.transactions {
			switch transaction.Type {
			case Expense:
				if transaction.SourceAccountID == req.SourceAccountID {
					impact, err = s.addSafety(impact, -transaction.Amount)
				}
			case Income:
				if transaction.DestinationAccountID == req.SourceAccountID {
					impact, err = s.addSafety(impact, transaction.Amount)
				}

			case Transfer:
				if transaction.SourceAccountID == req.SourceAccountID {

					impact, err = s.addSafety(impact, -transaction.Amount)
				} else if transaction.DestinationAccountID == req.SourceAccountID {
					impact, err = s.addSafety(impact, transaction.Amount)
				}
			}
			if err != nil {
				return Transaction{}, err
			}
		}
		availableBalance, err := s.addSafety(openingBalance, impact)
		if err != nil {
			return Transaction{}, err
		}

		if req.Amount > availableBalance {
			return Transaction{}, ErrInsufficientFund
		}

	}

	transaction := Transaction{
		ID:                   uuid.NewString(),
		Type:                 req.Type,
		SourceAccountID:      req.SourceAccountID,
		DestinationAccountID: req.DestinationAccountID,
		Amount:               req.Amount,
		Description:          req.Description,
		CreatedAt:            time.Now().UTC(),
	}

	s.transactions[transaction.ID] = transaction

	return transaction, nil

}

func (s *Store) GetAll() []Transaction {
	s.mu.RLock()

	// make a empty list
	transactions := make([]Transaction, 0, len(s.transactions))

	// loop throw the transactions
	for _, transaction := range s.transactions {
		transactions = append(transactions, transaction)
	}

	s.mu.RUnlock()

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

func (s *Store) CalculateAccountImpact(accountID string) (int64, error) {

	var total int64
	var err error
	s.mu.RLock()

	// make a empty list
	allTransactions := make([]Transaction, 0, len(s.transactions))

	// loop throw the transactions
	for _, transaction := range s.transactions {
		allTransactions = append(allTransactions, transaction)
	}

	s.mu.RUnlock()

	for _, transaction := range allTransactions {
		switch transaction.Type {
		case Income:
			if transaction.DestinationAccountID == accountID {
				total, err = s.addSafety(total, transaction.Amount)
			}
		case Expense:
			if transaction.SourceAccountID == accountID {
				total, err = s.addSafety(total, -transaction.Amount)

			}
		case Transfer:
			if transaction.DestinationAccountID == accountID {
				total, err = s.addSafety(total, transaction.Amount)
			} else if transaction.SourceAccountID == accountID {
				total, err = s.addSafety(total, -transaction.Amount)
			}
		}
		if err != nil {
			return 0, err
		}
	}

	return int64(total), err
}

func (s *Store) addSafety(a, b int64) (int64, error) {
	if b > 0 && a > math.MaxInt64-b {
		return 0, errors.New("integer overflow")
	}

	if b < 0 && a < math.MinInt64-b {
		return 0, errors.New("integer underflow")
	}

	return a + b, nil
}
