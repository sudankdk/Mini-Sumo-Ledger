package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

type AccountType string

const (
	AccountTypeAsset     AccountType = "asset"
	AccountTypeLiability AccountType = "liability"
	AccountTypeEquity    AccountType = "equity"
	AccountTypeIncome    AccountType = "income"
	AccountTypeExpense   AccountType = "expense"
)

type Account struct {
	Id          uuid.UUID   `json:"id"`
	Code        string      `json:"code"`
	Name        string      `json:"name"`
	Type        AccountType `json:"type"`
	Description string      `json:"description,omitempty"`
	IsActive    bool        `json:"is_active"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
	ParentId    *uuid.UUID  `json:"parent_id,omitempty"`
	LedgerId    uuid.UUID   `json:"ledger_id"`
}

type AccountNode struct {
	Account
	Children []*AccountNode
}

func (a Account) Validate() error {
	if a.ParentId != nil && *a.ParentId == a.Id {
		return errors.New("account cannot be its own parent")
	}
	return nil
}
