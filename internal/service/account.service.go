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
	BuildAccountTree(accounts []*domain.Account) ([]*domain.AccountNode, error)
}

type accountService struct {
	repo repo.AccountRepository
}

// BuildAccountTree implements [AccountService].
func (a *accountService) BuildAccountTree(accounts []*domain.Account) ([]*domain.AccountNode, error) {
	accountMap := make(map[uuid.UUID]*domain.AccountNode)
	var roots []*domain.AccountNode

	for _, acc := range accounts {
		if err := acc.Validate(); err != nil {
			continue
		}
		node := &domain.AccountNode{
			Account: *acc,
		}
		accountMap[acc.Id] = node
	}

	for _, node := range accountMap {
		if node.ParentId != nil {
			parentNode, exists := accountMap[*node.ParentId]
			if exists {
				parentNode.Children = append(parentNode.Children, node)
			}
		}
		roots = append(roots, node)
	}
	return roots, nil
}

// CreateAccount implements [AccountService].
func (a *accountService) CreateAccount(ctx context.Context, account *dto.CreateAccountRequest) error {
	domainAccount := &domain.Account{
		Code:        account.Code,
		Name:        account.Name,
		Type:        domain.AccountType(account.Type),
		Description: account.Description,
		IsActive:    account.IsActive,
		ParentId:    account.ParentId,
		LedgerId:    account.LedgerId,
	}
	if err := domainAccount.Validate(); err != nil {
		return err
	}
	return a.repo.CreateAccount(ctx, domainAccount)
}

// DeleteAccount implements [AccountService].
func (a *accountService) DeleteAccount(ctx context.Context, id uuid.UUID) error {
	_, err := a.GetAccountByID(ctx, id)
	if err != nil {
		return err
	}
	return a.repo.DeleteAccount(ctx, id)
}

// GetAccountByID implements [AccountService].
func (a *accountService) GetAccountByID(ctx context.Context, id uuid.UUID) (*domain.Account, error) {
	return a.repo.GetAccountByID(ctx, id)
}

// GetAccountTree implements [AccountService].
func (a *accountService) GetAccountTree(ctx context.Context, ledgerId uuid.UUID) ([]*domain.AccountNode, error) {
	accounts, err := a.repo.ListAccountsByLedger(ctx, ledgerId, nil)
	if err != nil {
		return nil, err
	}

	return a.BuildAccountTree(accounts)
}

// ListAccounts implements [AccountService].
func (a *accountService) ListAccounts(ctx context.Context, args *helper.ListArgs) ([]*domain.Account, error) {
	return a.repo.ListAccounts(ctx, args)
}

// UpdateAccount implements [AccountService].
func (a *accountService) UpdateAccount(ctx context.Context, id uuid.UUID, account *dto.UpdateAccountRequest) error {
	acc, err := a.GetAccountByID(ctx, id)
	if err != nil {
		return err
	}
	if account.Code != nil {
		acc.Code = *account.Code
	}
	if account.Name != nil {
		acc.Name = *account.Name
	}
	if account.Type != nil {
		acc.Type = domain.AccountType(*account.Type)
	}
	if account.Description != nil {
		acc.Description = *account.Description
	}
	if account.IsActive != nil {
		acc.IsActive = *account.IsActive
	}
	if account.ParentId != nil {
		acc.ParentId = account.ParentId
	}
	return a.repo.UpdateAccount(ctx, id, acc)
}

var _ AccountService = (*accountService)(nil) // compile-time check to ensure accountService implements AccountService

func NewAccountService(repo repo.AccountRepository) AccountService {
	return &accountService{repo: repo}
}
