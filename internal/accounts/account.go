package account

import (
	"errors"
	"strings"
	"time"
)

type Account struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	Type           string    `json:"type"`
	Currency       string    `json:"currency"`
	OpeningBalance int64     `json:"opening_balance"`
	IsArchived     bool      `json:"is_archived"`
	CreatedAt      time.Time `json:"created_at"`
}

type CreateAccountRequest struct {
	Name           string `json:"name"`
	Type           string `json:"type"`
	Currency       string `json:"currency"`
	OpeningBalance int64  `json:"opening_balance"`
}

type UpdateAccountRequest struct {
	Name *string `json:"name"`
	Type *string `json:"type"`
}

var allowedAccountTypes = map[string]bool{
	"cash":          true,
	"bank":          true,
	"mobile_wallet": true,
	"credit_card":   true,
}

var (
	ErrAccountNotFound = errors.New("account not found")
	ErrAccountArchived = errors.New("account is archived")
)

func (req CreateAccountRequest) ValidateAccountCreate() map[string]string {
	errors := map[string]string{}

	name := strings.TrimSpace(req.Name)

	if name == "" {
		errors["name"] = "Name is required"
	}

	if req.Type == "" {
		errors["type"] = "Account type is required"
	} else if !allowedAccountTypes[req.Type] {
		errors["type"] = "Account type is not supported. Use cash, bank, mobile_wallet or credit_card as type"
	}

	if req.Currency == "" {
		errors["currency"] = "Currency is required"
	} else if req.Currency != "BDT" {
		errors["currency"] = "Only BDT is allowed right now"
	}

	if req.OpeningBalance < 0 {
		errors["opening_balance"] = "Opening balance can not be less than 0"
	}

	return errors
}

func (req UpdateAccountRequest) ValidateAccountUpdate() map[string]string {
	errors := map[string]string{}

	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if name == "" {
			errors["name"] = "Name can not be empty"
		}

		// if name == "null" {
		// 	errors["name"] = "Name can not be set as null"
		// }
	}
	if req.Type != nil {
		if *req.Type == "" {
			errors["type"] = "Account type can not be empty"
		} else if !allowedAccountTypes[*req.Type] {
			errors["type"] = "Account type is not supported. Use cash, bank, mobile_wallet or credit_card as type"
		}
	}

	if req.Name == nil && req.Type == nil {
		errors["request"] = "Empty update request sent"
	}

	return errors

}
