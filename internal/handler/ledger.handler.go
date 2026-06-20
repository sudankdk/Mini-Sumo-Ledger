package handler

import (
	"encoding/json"
	"net/http"

	"github.com/sudankdk/ledger/internal/dto"
	"github.com/sudankdk/ledger/internal/helper"
	"github.com/sudankdk/ledger/internal/service"
)

type LedgerHandler struct {
	srv service.LedgerService
}

func NewLedgerHandler(srv service.LedgerService) *LedgerHandler {
	return &LedgerHandler{srv: srv}
}

var ErrorResponse = struct {
	Message string `json:"message"`
}{}

// CreateLedger godoc
// @Summary Create a new ledger
// @Description Create a new ledger with the provided details
// @Tags Ledgers
// @Accept json
// @Produce json
// @Param ledger body dto.CreateLedgerRequest true "Ledger details"
// @Success 201 {object} dto.CreateLedgerResponse
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /ledgers [post]
func (h *LedgerHandler) CreateLedger(w http.ResponseWriter, r *http.Request) {
	var ledger *dto.CreateLedgerRequest
	if err := json.NewDecoder(r.Body).Decode(&ledger); err != nil {
		helper.WriteJsonErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if ledger.Name == "" || ledger.BaseCurrency == "" {
		helper.WriteJsonErrorResponse(w, http.StatusBadRequest, "missing required fields")
		return
	}

	if err := h.srv.CreateLedger(r.Context(), ledger); err != nil {
		helper.WriteJsonErrorResponse(w, http.StatusInternalServerError, "Failed to create ledger")
		return
	}

	helper.WriteJsonSuccessResponse(w, http.StatusCreated, dto.CreateLedgerResponse{Message: "Ledger created successfully"})
}
