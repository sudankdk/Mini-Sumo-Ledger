package repo

import (
	"context"
	"log"

	"github.com/google/uuid"
	"github.com/sudankdk/ledger/internal/db/connection"
	"github.com/sudankdk/ledger/internal/domain"
	"github.com/sudankdk/ledger/internal/helper"
)

type AccountRepository interface {
	// CreateAccount creates a new account.
	CreateAccount(ctx context.Context, account *domain.Account) error

	// GetAccountByID retrieves an account by its ID.
	GetAccountByID(ctx context.Context, id uuid.UUID) (*domain.Account, error)

	// UpdateAccount updates an existing account.
	UpdateAccount(ctx context.Context, id uuid.UUID, account *domain.Account) error

	// DeleteAccount deletes an account by its ID.
	DeleteAccount(ctx context.Context, id uuid.UUID) error

	// ListAccounts retrieves a list of all accounts.
	ListAccounts(ctx context.Context, args *helper.ListArgs) ([]*domain.Account, error)

	// ListAccountsByLedger retrieves a list of accounts for a specific ledger.
	ListAccountsByLedger(ctx context.Context, ledgerId uuid.UUID, args *helper.ListArgs) ([]*domain.Account, error)
}

type accountRepo struct {
	db *connection.DB
}

// ListAccountsByLedger implements [AccountRepository].
func (a *accountRepo) ListAccountsByLedger(ctx context.Context, ledgerId uuid.UUID, args *helper.ListArgs) ([]*domain.Account, error) {
	if args.Limit <= 0 {
		args.Limit = 20
	}

	if args.Offset < 0 {
		args.Offset = 0
	}
	if args.SortBy == "" {
		args.SortBy = "created_at"
	}

	query := `
	SELECT id, code, name, type, description, is_active, parent_id, ledger_id, created_at, updated_at 
	FROM accounts 
	WHERE ledger_id = $1
	ORDER BY ` + args.SortBy + ` DESC 
	LIMIT $2 OFFSET $3
	`

	rows, err := a.db.Pool.Query(ctx, query, ledgerId, args.Limit, args.Offset)
	if err != nil {
		log.Printf("Error listing Accounts by Ledger %s: %v", ledgerId, err)
		return nil, err
	}
	defer rows.Close()

	var accounts []*domain.Account
	for rows.Next() {
		var account domain.Account
		err := rows.Scan(
			&account.Id,
			&account.Code,
			&account.Name,
			&account.Type,
			&account.Description,
			&account.IsActive,
			&account.ParentId,
			&account.LedgerId,
			&account.CreatedAt,
			&account.UpdatedAt,
		)
		if err != nil {
			log.Printf("Error scanning Account by Ledger %s: %v", ledgerId, err)
			return nil, err
		}
		accounts = append(accounts, &account)
	}

	return accounts, nil
}

func (a *accountRepo) CreateAccount(ctx context.Context, account *domain.Account) error {
	log.Printf("Creating Account %s in repo", account.Name)

	account.Id = uuid.New()

	query := `
		INSERT INTO accounts (
			id,
			code,
			name,
			type,
			description,
			is_active,
			parent_id,
			ledger_id,
			created_at,
			updated_at
		)
		VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, NOW(), NOW()
		)
	`

	_, err := a.db.Pool.Exec(
		ctx,
		query,
		account.Id,
		account.Code,
		account.Name,
		account.Type,
		account.Description,
		account.IsActive,
		account.ParentId,
		account.LedgerId,
	)

	if err != nil {
		log.Printf("Error creating Account %s: %v", account.Name, err)
		return err
	}

	return nil
}

// DeleteAccount implements [AccountRepository].
func (a *accountRepo) DeleteAccount(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM accounts WHERE id = $1`
	_, err := a.db.Pool.Exec(ctx, query, id)
	if err != nil {
		log.Printf("Error deleting Account %s: %v", id, err)
		return err
	}
	return nil
}

// GetAccountByID implements [AccountRepository].
func (a *accountRepo) GetAccountByID(ctx context.Context, id uuid.UUID) (*domain.Account, error) {
	query := `
	SELECT id, code, name, type, description, is_active, parent_id, ledger_id, created_at, updated_at 
	FROM accounts 
	WHERE id = $1
	`
	var account domain.Account
	err := a.db.Pool.QueryRow(ctx, query, id).Scan(
		&account.Id,
		&account.Code,
		&account.Name,
		&account.Type,
		&account.Description,
		&account.IsActive,
		&account.ParentId,
		&account.LedgerId,
		&account.CreatedAt,
		&account.UpdatedAt,
	)
	if err != nil {
		log.Printf("Error fetching Account %s: %v", id, err)
		return nil, err
	}
	return &account, nil
}

// ListAccounts implements [AccountRepository].
func (a *accountRepo) ListAccounts(ctx context.Context, args *helper.ListArgs) ([]*domain.Account, error) {
	if args.Limit <= 0 {
		args.Limit = 20
	}

	if args.Offset < 0 {
		args.Offset = 0
	}
	if args.SortBy == "" {
		args.SortBy = "created_at"
	}

	query := `
	SELECT id, code, name, type, description, is_active, parent_id, ledger_id, created_at, updated_at 
	FROM accounts 
	ORDER BY ` + args.SortBy + ` DESC 
	LIMIT $1 OFFSET $2
	`

	rows, err := a.db.Pool.Query(ctx, query, args.Limit, args.Offset)
	if err != nil {
		log.Printf("Error listing Accounts: %v", err)
		return nil, err
	}
	defer rows.Close()

	var accounts []*domain.Account
	for rows.Next() {
		var account domain.Account
		err := rows.Scan(
			&account.Id,
			&account.Code,
			&account.Name,
			&account.Type,
			&account.Description,
			&account.IsActive,
			&account.ParentId,
			&account.LedgerId,
			&account.CreatedAt,
			&account.UpdatedAt,
		)
		if err != nil {
			log.Printf("Error scanning Account: %v", err)
			return nil, err
		}
		accounts = append(accounts, &account)
	}

	return accounts, nil
}

// UpdateAccount implements [AccountRepository].
func (a *accountRepo) UpdateAccount(ctx context.Context, id uuid.UUID, account *domain.Account) error {
	query := `
		UPDATE accounts 
		SET code = $1, name = $2, type = $3, description = $4, is_active = $5, parent_id = $6, ledger_id = $7, updated_at = NOW()
		WHERE id = $8
	`
	_, err := a.db.Pool.Exec(
		ctx,
		query,
		account.Code,
		account.Name,
		account.Type,
		account.Description,
		account.IsActive,
		account.ParentId,
		account.LedgerId,
		id,
	)
	if err != nil {
		log.Printf("Error updating Account %s: %v", id, err)
		return err
	}
	return nil
}

var _ AccountRepository = (*accountRepo)(nil) // compile-time check to ensure accountRepo implements AccountRepository

func NewAccountRepository(db *connection.DB) AccountRepository {
	return &accountRepo{db: db}
}
