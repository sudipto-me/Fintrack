package account

import (
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

type Store struct {
	mu       sync.Mutex
	accounts map[string]Account
}

func NewStore() *Store {
	return &Store{
		accounts: make(map[string]Account),
	}
}

func (s *Store) Create(req CreateAccountRequest) Account {
	account := Account{
		ID:             uuid.NewString(),
		Name:           strings.TrimSpace(req.Name),
		Type:           req.Type,
		Currency:       req.Currency,
		OpeningBalance: req.OpeningBalance,
		IsArchived:     false,
		CreatedAt:      time.Now().UTC(),
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.accounts[account.ID] = account

	return account
}

func (s *Store) GetAll() []Account {
	s.mu.Lock()
	defer s.mu.Unlock()

	// now we make a empty list.
	accounts := make([]Account, 0, len(s.accounts))

	// loop throw the accounts and put single accounts inside the array.
	for _, account := range s.accounts {
		accounts = append(accounts, account)
	}

	// sort them via created at
	sort.Slice(accounts, func(i, j int) bool {
		a := accounts[i]
		b := accounts[j]

		if !a.CreatedAt.Equal(b.CreatedAt) {
			return a.CreatedAt.Before(b.CreatedAt)
		}

		return a.ID < b.ID

		//return accounts[i].CreatedAt.Before(accounts[j].CreatedAt)
	})

	return accounts
}

func (s *Store) GetByID(id string) (Account, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// get account information via id from the store.
	account, found := s.accounts[id]
	return account, found
}

func (s *Store) Update(id string, req UpdateAccountRequest) (Account, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	account, found := s.accounts[id]

	if found && !account.IsArchived {
		if req.Name != nil && *req.Name != "" {
			account.Name = strings.TrimSpace(*req.Name)
		}
		if req.Type != nil && *req.Type != "" {
			account.Type = *req.Type
		}

		s.accounts[id] = account

		return account, nil
	}

	if !found {
		return account, ErrAccountNotFound
	}

	if account.IsArchived {
		return account, ErrAccountArchived
	}

	return Account{}, ErrAccountNotFound

}

func (s *Store) Archive(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	account, found := s.accounts[id]

	if !found {
		return ErrAccountNotFound
	}

	if account.IsArchived {
		return ErrAccountArchived
	}

	account.IsArchived = true
	s.accounts[id] = account

	return nil
}
