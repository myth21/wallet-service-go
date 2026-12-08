package service

import (
	"context"
	"errors"
	"testing"

	"wallet-service-go/internal/model"
	"wallet-service-go/internal/repository"
)

// Fake-репозиторий для тестирования сервиса без настоящей БД.
type fakeWalletRepository struct {
	changeBalanceFunc func(ctx context.Context, id string, delta int64) (int64, error)
	getBalanceFunc    func(ctx context.Context, id string) (int64, error)

	changeBalanceCalls int
	getBalanceCalls    int

	lastID    string
	lastDelta int64
}

func (f *fakeWalletRepository) ChangeBalance(
	ctx context.Context,
	id string,
	delta int64,
) (int64, error) {
	f.changeBalanceCalls++
	f.lastID = id
	f.lastDelta = delta

	return f.changeBalanceFunc(ctx, id, delta)
}

func (f *fakeWalletRepository) GetBalance(
	ctx context.Context,
	id string,
) (int64, error) {
	f.getBalanceCalls++
	f.lastID = id

	return f.getBalanceFunc(ctx, id)
}

// Проверяем ChangeBalance.
func TestWalletService_ChangeBalance(t *testing.T) {
	dbError := errors.New("database connection failed")

	tests := []struct {
		name          string
		amount        int64
		operationType string
		repoBalance   int64
		repoError     error
		wantBalance   int64
		wantDelta     int64
		wantError     error
		wantRepoCalls int
	}{
		{
			name:          "successful deposit",
			amount:        100,
			operationType: "DEPOSIT",
			repoBalance:   1100,
			wantBalance:   1100,
			wantDelta:     100,
			wantRepoCalls: 1,
		},
		{
			name:          "successful withdraw",
			amount:        100,
			operationType: "WITHDRAW",
			repoBalance:   900,
			wantBalance:   900,
			wantDelta:     -100,
			wantRepoCalls: 1,
		},
		{
			name:          "zero amount",
			amount:        0,
			operationType: "DEPOSIT",
			wantError:     ErrInvalidAmount,
		},
		{
			name:          "negative amount",
			amount:        -100,
			operationType: "DEPOSIT",
			wantError:     ErrInvalidAmount,
		},
		{
			name:          "amount exceeds maximum",
			amount:        model.MaxAmount + 1,
			operationType: "DEPOSIT",
			wantError:     ErrInvalidAmount,
		},
		{
			name:          "invalid operation",
			amount:        100,
			operationType: "TRANSFER",
			wantError:     ErrInvalidOperation,
		},
		{
			name:          "wallet not found",
			amount:        100,
			operationType: "DEPOSIT",
			repoError:     repository.ErrWalletNotFound,
			wantDelta:     100,
			wantError:     model.ErrWalletNotFound,
			wantRepoCalls: 1,
		},
		{
			name:          "insufficient funds",
			amount:        100,
			operationType: "WITHDRAW",
			repoError:     repository.ErrInsufficientFunds,
			wantDelta:     -100,
			wantError:     model.ErrInsufficientFunds,
			wantRepoCalls: 1,
		},
		{
			name:          "repository error",
			amount:        100,
			operationType: "DEPOSIT",
			repoError:     dbError,
			wantDelta:     100,
			wantError:     dbError,
			wantRepoCalls: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeWalletRepository{
				changeBalanceFunc: func(
					ctx context.Context,
					id string,
					delta int64,
				) (int64, error) {
					return tt.repoBalance, tt.repoError
				},
			}

			s := NewWalletService(repo)

			balance, err := s.ChangeBalance(
				context.Background(),
				"test-wallet-id",
				tt.amount,
				tt.operationType,
			)

			if !errors.Is(err, tt.wantError) {
				t.Errorf("error = %v, want %v", err, tt.wantError)
			}

			if balance != tt.wantBalance {
				t.Errorf("balance = %d, want %d", balance, tt.wantBalance)
			}

			if repo.changeBalanceCalls != tt.wantRepoCalls {
				t.Errorf(
					"repository calls = %d, want %d",
					repo.changeBalanceCalls,
					tt.wantRepoCalls,
				)
			}

			if tt.wantRepoCalls > 0 && repo.lastDelta != tt.wantDelta {
				t.Errorf("delta = %d, want %d", repo.lastDelta, tt.wantDelta)
			}

			if tt.wantRepoCalls > 0 && repo.lastID != "test-wallet-id" {
				t.Errorf("id = %s, want test-wallet-id", repo.lastID)
			}
		})
	}
}

// Проверяем GetBalance.
func TestWalletService_GetBalance(t *testing.T) {
	dbError := errors.New("database connection failed")

	tests := []struct {
		name        string
		repoBalance int64
		repoError   error
		wantBalance int64
		wantError   error
	}{
		{
			name:        "successful get balance",
			repoBalance: 1500,
			wantBalance: 1500,
		},
		{
			name:      "wallet not found",
			repoError: repository.ErrWalletNotFound,
			wantError: model.ErrWalletNotFound,
		},
		{
			name:      "repository error",
			repoError: dbError,
			wantError: dbError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeWalletRepository{
				getBalanceFunc: func(
					ctx context.Context,
					id string,
				) (int64, error) {
					return tt.repoBalance, tt.repoError
				},
			}

			s := NewWalletService(repo)

			balance, err := s.GetBalance(
				context.Background(),
				"test-wallet-id",
			)

			if !errors.Is(err, tt.wantError) {
				t.Errorf("error = %v, want %v", err, tt.wantError)
			}

			if balance != tt.wantBalance {
				t.Errorf("balance = %d, want %d", balance, tt.wantBalance)
			}

			if repo.getBalanceCalls != 1 {
				t.Errorf("repository calls = %d, want 1", repo.getBalanceCalls)
			}

			if repo.lastID != "test-wallet-id" {
				t.Errorf("id = %s, want test-wallet-id", repo.lastID)
			}
		})
	}
}
