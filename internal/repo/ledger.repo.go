package repo

import (
	"context"
	"log"

	"github.com/google/uuid"
	"github.com/sudankdk/ledger/internal/db/connection"
	"github.com/sudankdk/ledger/internal/domain"
	"github.com/sudankdk/ledger/internal/helper"
)

// interface for ledger repository
type LedgerRepository interface {
	// CreateLedger creates a new ledger in the database.
	CreateLedger(ctx context.Context, ledger *domain.Ledger) error

	// GetLedgerByID retrieves a ledger by its ID.
	GetLedgerByID(ctx context.Context, id string) (*domain.Ledger, error)

	// UpdateLedger updates an existing ledger in the database.
	UpdateLedger(ctx context.Context, ledger *domain.Ledger) error

	// DeleteLedger deletes a ledger from the database by its ID.
	DeleteLedger(ctx context.Context, id string) error

	// ListLedgers retrieves a list of all ledgers in the database.
	ListLedgers(ctx context.Context, args *helper.ListArgs) ([]*domain.Ledger, error)
}

type ledgerRepo struct {
	// db connection or any other dependencies can be added here
	db *connection.DB
}

var _ LedgerRepository = (*ledgerRepo)(nil) // compile-time check to ensure ledgerRepo implements LedgerRepository

// CreateLedger implements [LedgerRepository].
func (l *ledgerRepo) CreateLedger(ctx context.Context, ledger *domain.Ledger) error {
	log.Printf("Creating Ledger %s", ledger.Id)
	id := uuid.New()

	query := `INSERT INTO ledger (id, name, description, base_currency, status, created_at, updated_at)
			  VALUES ($1, $2, $3, $4, $5, NOW(), NOW())`
	_, err := l.db.Pool.Exec(ctx, query,
		id,
		ledger.Name,
		ledger.Description,
		ledger.BaseCurrency,
		ledger.Status,
	)
	if err != nil {
		log.Printf("Error creating ledger: %v", err)
		return err
	}
	return nil
}

// DeleteLedger implements [LedgerRepository].
func (l *ledgerRepo) DeleteLedger(ctx context.Context, id string) error {
	log.Printf("Deleting Ledger %s", id)

	query := `DELETE FROM ledger WHERE id = $1`
	_, err := l.db.Pool.Exec(ctx, query, id)
	if err != nil {
		log.Printf("Error deleting ledger: %v", err)
		return err
	}
	return nil
}

// GetLedgerByID implements [LedgerRepository].
func (l *ledgerRepo) GetLedgerByID(ctx context.Context, id string) (*domain.Ledger, error) {
	log.Printf("Retrieving Ledger %s", id)

	query := `SELECT id, name, description, base_currency, status, created_at, updated_at FROM ledger WHERE id = $1`
	ledger := &domain.Ledger{}
	err := l.db.Pool.QueryRow(ctx, query, id).Scan(
		&ledger.Id,
		&ledger.Name,
		&ledger.Description,
		&ledger.BaseCurrency,
		&ledger.Status,
		&ledger.CreatedAt,
		&ledger.UpdatedAt,
	)
	if err != nil {
		log.Printf("Error retrieving ledger: %v", err)
		return nil, err
	}
	return ledger, nil
}

// ListLedgers implements [LedgerRepository].
func (l *ledgerRepo) ListLedgers(ctx context.Context, args *helper.ListArgs) ([]*domain.Ledger, error) {
	if args.Limit <= 0 {
		args.Limit = 20
	}

	if args.Offset < 0 {
		args.Offset = 0
	}
	if args.SortBy == "" {
		args.SortBy = "created_at"
	}

	log.Printf("Listing Ledgers with limit %d, offset %d, sort by %s", args.Limit, args.Offset, args.SortBy)
	query := `
		SELECT id, name, description, base_currency, status, created_at, updated_at
		FROM ledger
		ORDER BY $1 DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := l.db.Pool.Query(ctx, query, args.SortBy, args.Limit, args.Offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	ledgers := make([]*domain.Ledger, 0, args.Limit)

	for rows.Next() {
		ledger := new(domain.Ledger)

		err := rows.Scan(
			&ledger.Id,
			&ledger.Name,
			&ledger.Description,
			&ledger.BaseCurrency,
			&ledger.Status,
			&ledger.CreatedAt,
			&ledger.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		ledgers = append(ledgers, ledger)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return ledgers, nil
}

// UpdateLedger implements [LedgerRepository].
func (l *ledgerRepo) UpdateLedger(ctx context.Context, ledger *domain.Ledger) error {
	log.Printf("Updating Ledger %s", ledger.Id)

	query := `UPDATE ledger SET name = $1, description = $2, base_currency = $3, status = $4, updated_at = NOW() WHERE id = $5`
	_, err := l.db.Pool.Exec(ctx, query,
		ledger.Name,
		ledger.Description,
		ledger.BaseCurrency,
		ledger.Status,
		ledger.Id,
	)
	if err != nil {
		log.Printf("Error updating ledger: %v", err)
		return err
	}
	return nil
}

// NewLedgerRepository creates a new instance of LedgerRepository.
func NewLedgerRepository(db *connection.DB) LedgerRepository {
	return &ledgerRepo{
		db: db,
	}
}
