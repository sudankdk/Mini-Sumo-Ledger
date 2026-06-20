package dto

import (
	"time"

	"github.com/google/uuid"
	"github.com/sudankdk/ledger/internal/domain"
)

type CreateLedgerRequest struct {
	Name         string `json:"name" validate:"required"`
	Description  string `json:"description,omitempty"`
	BaseCurrency string `json:"base_currency" validate:"required,len=3"`
	Status       string `json:"status" validate:"required,oneof=active inactive"`
}

type UpdateLedgerRequest struct {
	Description  string `json:"description,omitempty"`
	BaseCurrency string `json:"base_currency,omitempty"`
	Status       string `json:"status,omitempty"`
}

type CreateLedgerResponse struct {
	Message string `json:"message"`
}

type DeleteLedgerResponse struct {
	Message string `json:"message"`
}

type UpdateLedgerResponse struct {
	Message string `json:"message"`
}

type GetLedgerResponse struct {
	Id           uuid.UUID `json:"id"`
	Name         string    `json:"name"`
	Description  string    `json:"description,omitempty"`
	BaseCurrency string    `json:"base_currency"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type ListLedgersResponse struct {
	Ledgers []*domain.Ledger `json:"ledgers"`
}
