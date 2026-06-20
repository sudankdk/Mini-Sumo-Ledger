package domain

import (
	"time"

	"github.com/google/uuid"
)

// Ledger represents a financial ledger in the system.
type Ledger struct {
	Id           uuid.UUID `json:"id"`
	Name         string    `json:"name"`
	Description  string    `json:"description,omitempty"`
	BaseCurrency string    `json:"base_currency" validate:"required,len=3"`
	Status       string    `json:"status" validate:"required,oneof=active inactive"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
