package dto

import (
	"time"

	"github.com/google/uuid"
)

type CreateAccountRequest struct {
	Code        string     `json:"code" validate:"required"`
	Name        string     `json:"name" validate:"required"`
	Type        string     `json:"type" validate:"required,oneof=asset liability equity income expense"`
	Description string     `json:"description,omitempty"`
	IsActive    bool       `json:"is_active"`
	ParentId    *uuid.UUID `json:"parent_id,omitempty"`
	LedgerId    uuid.UUID  `json:"ledger_id" validate:"required,uuid4"`
}

type UpdateAccountRequest struct {
	Code        *string    `json:"code,omitempty"`
	Name        *string    `json:"name,omitempty"`
	Type        *string    `json:"type,omitempty" validate:"omitempty,oneof=asset liability equity income expense"`
	Description *string    `json:"description,omitempty"`
	IsActive    *bool      `json:"is_active,omitempty"`
	ParentId    *uuid.UUID `json:"parent_id,omitempty"`
}

type ListAccountsResponse struct {
	Accounts []*AccountResponse `json:"accounts"`
}

type AccountResponse struct {
	Id          string     `json:"id"`
	Code        string     `json:"code"`
	Name        string     `json:"name"`
	Type        string     `json:"type"`
	Description *string    `json:"description,omitempty"`
	IsActive    bool       `json:"is_active"`
	ParentId    *uuid.UUID `json:"parent_id,omitempty"`
	LedgerId    string     `json:"ledger_id"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type CreateAccountResponse struct {
	Id string `json:"id"`
}

type UpdateAccountResponse struct {
	Id string `json:"id"`
}

type DeleteAccountResponse struct {
	Id string `json:"id"`
}
