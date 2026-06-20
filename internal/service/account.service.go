package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/sudankdk/ledger/internal/domain"
	"github.com/sudankdk/ledger/internal/dto"
	"github.com/sudankdk/ledger/internal/helper"
	"github.com/sudankdk/ledger/internal/repo"
)

type AccountService interface {
	// CreateAccount creates a new account.
	CreateAccount(ctx context.Context, account *dto.CreateAccountRequest) error

	// GetAccountByID retrieves an account by its ID.
	GetAccountByID(ctx context.Context, id uuid.UUID) (*domain.Account, error)

	// UpdateAccount updates an existing account.
	UpdateAccount(ctx context.Context, id uuid.UUID, account *dto.UpdateAccountRequest) error

	// DeleteAccount deletes an account by its ID.
	DeleteAccount(ctx context.Context, id uuid.UUID) error

	// ListAccounts retrieves a list of all accounts.
	ListAccounts(ctx context.Context, args *helper.ListArgs) ([]*domain.Account, error)

	// GetAccountTree retrieves the account tree for a given ledger ID.
	GetAccountTree(ctx context.Context, ledgerId uuid.UUID) ([]*domain.AccountNode, error)

	// Build AccountTree builds a hierarchical tree of accounts from a flat list of accounts.
	BuildAccountTree(accounts []*domain.Account) []*domain.AccountNode
}

type accountService struct {
	repo repo.AccountRepository
}

// BuildAccountTree implements [AccountService].
func (a *accountService) BuildAccountTree(accounts []*domain.Account) []*domain.AccountNode {
	panic("unimplemented")
}

// CreateAccount implements [AccountService].
func (a *accountService) CreateAccount(ctx context.Context, account *dto.CreateAccountRequest) error {
	panic("unimplemented")
}

// DeleteAccount implements [AccountService].
func (a *accountService) DeleteAccount(ctx context.Context, id uuid.UUID) error {
	panic("unimplemented")
}

// GetAccountByID implements [AccountService].
func (a *accountService) GetAccountByID(ctx context.Context, id uuid.UUID) (*domain.Account, error) {
	panic("unimplemented")
}

// GetAccountTree implements [AccountService].
func (a *accountService) GetAccountTree(ctx context.Context, ledgerId uuid.UUID) ([]*domain.AccountNode, error) {
	panic("unimplemented")
}

// ListAccounts implements [AccountService].
func (a *accountService) ListAccounts(ctx context.Context, args *helper.ListArgs) ([]*domain.Account, error) {
	panic("unimplemented")
}

// UpdateAccount implements [AccountService].
func (a *accountService) UpdateAccount(ctx context.Context, id uuid.UUID, account *dto.UpdateAccountRequest) error {
	panic("unimplemented")
}

var _ AccountService = (*accountService)(nil) // compile-time check to ensure accountService implements AccountService

func NewAccountService(repo repo.AccountRepository) AccountService {
	return &accountService{repo: repo}
}
