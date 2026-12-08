package service

import (
	"context"
	"errors"
	"wallet-service-go/internal/model"
	"wallet-service-go/internal/repository"
)

type WalletRepository interface {
	ChangeBalance(ctx context.Context, id string, delta int64) (int64, error)
	GetBalance(ctx context.Context, id string) (int64, error)
}

type WalletService struct {
	repo WalletRepository
}

func NewWalletService(repo WalletRepository) *WalletService {

	return &WalletService{
		repo: repo,
	}
}

func (s *WalletService) ChangeBalance(ctx context.Context, id string, amount int64, operationType string) (int64, error) {

	if amount <= 0 || amount > model.MaxAmount {
		return 0, ErrInvalidAmount
	}

	var delta int64

	switch model.OperationType(operationType) {
	case model.OperationDeposit:
		delta = amount
	case model.OperationWithdraw:
		delta = -amount
	default:
		return 0, ErrInvalidOperation
	}

	balance, err := s.repo.ChangeBalance(ctx, id, delta)
	switch {
	case errors.Is(err, repository.ErrWalletNotFound):
		return 0, model.ErrWalletNotFound
	case errors.Is(err, repository.ErrInsufficientFunds):
		return 0, model.ErrInsufficientFunds
	}

	return balance, err
}

func (s *WalletService) GetBalance(ctx context.Context, id string) (int64, error) {
	
	balance, err := s.repo.GetBalance(ctx, id)
	if errors.Is(err, repository.ErrWalletNotFound) {
		return 0, model.ErrWalletNotFound
	}

	return balance, err
}
