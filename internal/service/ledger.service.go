package service

import (
	"context"
	"log"

	"github.com/sudankdk/ledger/internal/domain"
	"github.com/sudankdk/ledger/internal/dto"
	"github.com/sudankdk/ledger/internal/helper"
	"github.com/sudankdk/ledger/internal/repo"
)

type LedgerService interface {
	// CreateLedger creates a new ledger.
	CreateLedger(ctx context.Context, ledger *dto.CreateLedgerRequest) error

	// GetLedgerByID retrieves a ledger by its ID.
	GetLedgerByID(ctx context.Context, id string) (*domain.Ledger, error)

	// UpdateLedger updates an existing ledger.
	UpdateLedger(ctx context.Context, id string, ledger *dto.UpdateLedgerRequest) error

	// DeleteLedger deletes a ledger by its ID.
	DeleteLedger(ctx context.Context, id string) error

	// ListLedgers retrieves a list of all ledgers.
	ListLedgers(ctx context.Context, args *helper.ListArgs) ([]*domain.Ledger, error)
}

type ledgerService struct {
	repo repo.LedgerRepository
}

var _ LedgerService = (*ledgerService)(nil) // compile-time check to ensure ledgerService implements LedgerService

// CreateLedger implements [LedgerService].
func (l *ledgerService) CreateLedger(ctx context.Context, ledger *dto.CreateLedgerRequest) error {

	domainLedger := &domain.Ledger{
		Name:         ledger.Name,
		Description:  ledger.Description,
		BaseCurrency: ledger.BaseCurrency,
		Status:       ledger.Status,
	}
	log.Printf("Creating Ledger %s in service", domainLedger.Name)
	return l.repo.CreateLedger(ctx, domainLedger)
}

// DeleteLedger implements [LedgerService].
func (l *ledgerService) DeleteLedger(ctx context.Context, id string) error {
	log.Printf("Deleting Ledger %s in service", id)
	_, err := l.GetLedgerByID(ctx, id)
	if err != nil {
		return err
	}
	return l.repo.DeleteLedger(ctx, id)
}

// GetLedgerByID implements [LedgerService].
func (l *ledgerService) GetLedgerByID(ctx context.Context, id string) (*domain.Ledger, error) {
	log.Printf("Getting Ledger %s in service", id)
	return l.repo.GetLedgerByID(ctx, id)
}

// ListLedgers implements [LedgerService].
func (l *ledgerService) ListLedgers(ctx context.Context, args *helper.ListArgs) ([]*domain.Ledger, error) {
	log.Printf("Listing Ledgers in service")
	return l.repo.ListLedgers(ctx, args)
}

// UpdateLedger implements [LedgerService].
func (l *ledgerService) UpdateLedger(ctx context.Context, id string, ledger *dto.UpdateLedgerRequest) error {
	log.Printf("Updating Ledger %s in service", id)
	led, err := l.GetLedgerByID(ctx, id)
	if err != nil {
		return err
	}
	if ledger.Description != "" {
		led.Description = ledger.Description
	}
	if ledger.BaseCurrency != "" {
		led.BaseCurrency = ledger.BaseCurrency
	}
	if ledger.Status != "" {
		led.Status = ledger.Status
	}

	return l.repo.UpdateLedger(ctx, led)
}

// NewLedgerService creates a new instance of LedgerService.
func NewLedgerService(repo repo.LedgerRepository) LedgerService {
	return &ledgerService{
		repo: repo,
	}
}
