package transaction

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

type TransactionType string

const (
	Income   TransactionType = "income"
	Expense  TransactionType = "expense"
	Transfer TransactionType = "transfer"
)

type Transaction struct {
	ID                   string          `json:"id"`
	Type                 TransactionType `json:"type"`
	Amount               int64           `json:"amount"`
	SourceAccountID      string          `json:"source_account_id"`
	DestinationAccountID string          `json:"destination_account_id"`
	Description          string          `json:"description"`
	CreatedAt            time.Time       `json:"created_at"`
}

type TransactionRequest struct {
	Type                 TransactionType `json:"type"`
	Amount               int64           `json:"amount"`
	SourceAccountID      string          `json:"source_account_id"`
	DestinationAccountID string          `json:"destination_account_id"`
	Description          string          `json:"description"`
}

type AccountBalanceResponse struct {
	AccountID      string `json:"account_id"`
	Currency       string `json:"currency"`
	OpeningBalance int64  `json:"opening_balance"`
	CurrentBalance int64  `json:"current_balance"`
}

var supportedTransactionTypes = map[TransactionType]bool{
	Income:   true,
	Expense:  true,
	Transfer: true,
}

var (
	ErrAccountNotFound  = errors.New("account not found")
	ErrAccountArchived  = errors.New("account is archived")
	ErrInsufficientFund = errors.New("insufficient fund")
)

func (req TransactionRequest) ValidateTransaction() error {

	if req.Type == "" {
		return errors.New("Transaction type is required")
	} else if !supportedTransactionTypes[req.Type] {
		return fmt.Errorf("Unsupported transaction type: %s", req.Type)
	}

	if req.Type == Income {
		if req.DestinationAccountID == "" {
			return errors.New("Destination account can not be empty for income")
		}
		_, destinationAccountErr := uuid.Parse(req.DestinationAccountID)
		if destinationAccountErr != nil {
			return errors.New("Malformed destination account id has been provided for income")
		}

		if req.SourceAccountID != "" {
			return errors.New("Source account has not been used in income")
		}
	}

	if req.Type == Expense {
		if req.SourceAccountID == "" {
			return errors.New("Source account can not be empty for expense")
		}
		_, sourceAccountErr := uuid.Parse(req.SourceAccountID)
		if sourceAccountErr != nil {
			return errors.New("Malformed source account id has been provided for expense")
		}

		if req.DestinationAccountID != "" {
			return errors.New("Destination account has not been used in expense")
		}
	}

	if req.Type == Transfer {
		if req.SourceAccountID == "" {
			return errors.New("Source account can not be empty for transfer")
		}
		sourceAccount, sourceAccountErr := uuid.Parse(req.SourceAccountID)
		if sourceAccountErr != nil {
			return errors.New("Malformed source account id has been provided for transfer")
		}

		if req.DestinationAccountID == "" {
			return errors.New("Destination account can not be empty for transfer")
		}

		destinationAccount, destinationAccountErr := uuid.Parse(req.DestinationAccountID)
		if destinationAccountErr != nil {
			return errors.New("Malformed destination account id has been provided for transfer")
		}

		if sourceAccount == destinationAccount {
			return errors.New("Source and Destination account can not be same in transfer")
		}

	}

	if req.Amount <= 0 {
		return errors.New("Transaction amount must be greater than zero")
	}

	return nil
}

func (transaction *TransactionRequest) Normalize() {
	transaction.Description = strings.TrimSpace(transaction.Description)
}
