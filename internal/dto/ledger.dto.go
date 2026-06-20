package dto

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
