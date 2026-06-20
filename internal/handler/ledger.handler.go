package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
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
	var ledger dto.CreateLedgerRequest
	if err := json.NewDecoder(r.Body).Decode(&ledger); err != nil {
		helper.WriteJsonErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if ledger.Name == "" || ledger.BaseCurrency == "" {
		helper.WriteJsonErrorResponse(w, http.StatusBadRequest, "missing required fields")
		return
	}

	if err := h.srv.CreateLedger(r.Context(), &ledger); err != nil {
		helper.WriteJsonErrorResponse(w, http.StatusInternalServerError, "Failed to create ledger")
		return
	}

	helper.WriteJsonSuccessResponse(w, http.StatusCreated, dto.CreateLedgerResponse{Message: "Ledger created successfully"})
}

// GetLedgerByID godoc
// @Summary Get a ledger by ID
// @Description Retrieve a ledger by its ID
// @Tags Ledgers
// @Accept json
// @Produce json
// @Param id path string true "Ledger ID"
// @Success 200 {object} domain.Ledger
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /ledgers/{id} [get]
func (h *LedgerHandler) GetLedgerByID(w http.ResponseWriter, r *http.Request) {
	log.Printf("ALL PARAMS: %+v", chi.RouteContext(r.Context()).URLParams)
	id := chi.URLParam(r, "id")
	if id == "" {
		helper.WriteJsonErrorResponse(w, http.StatusBadRequest, "missing required field: id")
		return
	}

	ledger, err := h.srv.GetLedgerByID(r.Context(), id)
	if err != nil {
		helper.WriteJsonErrorResponse(w, http.StatusInternalServerError, "Failed to retrieve ledger")
		return
	}

	helper.WriteJsonSuccessResponse(w, http.StatusOK, dto.GetLedgerResponse{
		Id:           ledger.Id,
		Name:         ledger.Name,
		Description:  ledger.Description,
		BaseCurrency: ledger.BaseCurrency,
		Status:       ledger.Status,
		CreatedAt:    time.Date(ledger.CreatedAt.Year(), ledger.CreatedAt.Month(), ledger.CreatedAt.Day(), ledger.CreatedAt.Hour(), ledger.CreatedAt.Minute(), ledger.CreatedAt.Second(), 0, ledger.CreatedAt.Location()),
		UpdatedAt:    time.Date(ledger.UpdatedAt.Year(), ledger.UpdatedAt.Month(), ledger.UpdatedAt.Day(), ledger.UpdatedAt.Hour(), ledger.UpdatedAt.Minute(), ledger.UpdatedAt.Second(), 0, ledger.UpdatedAt.Location()),
	})
}

// ListLedgers godoc
// @Summary List all ledgers
// @Description Retrieve a list of all ledgers with optional pagination and sorting
// @Tags Ledgers
// @Accept json
// @Produce json
// @Param limit query int false "Limit the number of ledgers returned"
// @Param offset query int false "Offset for pagination"
// @Param sort_by query string false "Sort by field (e.g., created_at)"
// @Success 200 {array} domain.Ledger
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /ledgers [get]
func (h *LedgerHandler) ListLedgers(w http.ResponseWriter, r *http.Request) {
	args := &helper.ListArgs{
		Limit:  20,
		Offset: 0,
		SortBy: "created_at",
	}

	if limit := r.URL.Query().Get("limit"); limit != "" {
		args.Limit = helper.ParseInt(limit, 20)
	}

	if offset := r.URL.Query().Get("offset"); offset != "" {
		args.Offset = helper.ParseInt(offset, 0)
	}

	if sortBy := r.URL.Query().Get("sort_by"); sortBy != "" {
		args.SortBy = sortBy
	}

	ledgers, err := h.srv.ListLedgers(r.Context(), args)
	if err != nil {
		helper.WriteJsonErrorResponse(w, http.StatusInternalServerError, "Failed to list ledgers")
		return
	}

	helper.WriteJsonSuccessResponse(w, http.StatusOK, dto.ListLedgersResponse{Ledgers: ledgers})
}

// UpdateLedger godoc
// @Summary Update a ledger
// @Description Update the details of an existing ledger
// @Tags Ledgers
// @Accept json
// @Produce json
// @Param id path string true "Ledger ID"
// @Param ledger body dto.UpdateLedgerRequest true "Updated ledger details"
// @Success 200 {object} dto.UpdateLedgerResponse
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /ledgers/{id} [put]
func (h *LedgerHandler) UpdateLedger(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		helper.WriteJsonErrorResponse(w, http.StatusBadRequest, "missing required field: id")
		return
	}

	var ledger dto.UpdateLedgerRequest
	if err := json.NewDecoder(r.Body).Decode(&ledger); err != nil {
		helper.WriteJsonErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := h.srv.UpdateLedger(r.Context(), id, &ledger); err != nil {
		helper.WriteJsonErrorResponse(w, http.StatusInternalServerError, "Failed to update ledger")
		return
	}

	helper.WriteJsonSuccessResponse(w, http.StatusOK, dto.UpdateLedgerResponse{Message: "Ledger updated successfully"})
}

// DeleteLedger godoc
// @Summary Delete a ledger
// @Description Delete a ledger by its ID
// @Tags Ledgers
// @Accept json
// @Produce json
// @Param id path string true "Ledger ID"
// @Success 200 {object} dto.DeleteLedgerResponse
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /ledgers/{id} [delete]
func (h *LedgerHandler) DeleteLedger(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		helper.WriteJsonErrorResponse(w, http.StatusBadRequest, "missing required field: id")
		return
	}

	if err := h.srv.DeleteLedger(r.Context(), id); err != nil {
		helper.WriteJsonErrorResponse(w, http.StatusInternalServerError, "Failed to delete ledger")
		return
	}

	helper.WriteJsonSuccessResponse(w, http.StatusOK, dto.DeleteLedgerResponse{Message: "Ledger deleted successfully"})
}
