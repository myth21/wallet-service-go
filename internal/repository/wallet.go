package repository

import (
	"context"
	"database/sql"
	"errors"
)

var ErrWalletNotFound = errors.New("wallet not found")
var ErrInsufficientFunds = errors.New("insufficient funds")

type WalletRepository struct {
	db *sql.DB
}

func NewWalletRepository(db *sql.DB) *WalletRepository {
	return &WalletRepository{
		db: db,
	}
}

// ChangeBalance атомарно изменяет баланс кошелька.
// Отрицательный баланс не допускается.
func (r *WalletRepository) ChangeBalance(ctx context.Context, id string, delta int64) (int64, error) {
	var balance int64

	// Условие balance + $1 >= 0 делает списание атомарным: параллельные UPDATE одной строки сериализуются на row lock,
	// а уход в минус предотвращается самим запросом.
	row := r.db.QueryRowContext(
		ctx,
		`UPDATE wallets
		 SET 
		 	balance = balance + $1,
		  	updated_at = NOW()
		 WHERE id = $2 AND balance + $1 >= 0
		 RETURNING balance`,
		delta, id,
	)

	if err := row.Scan(&balance); err != nil {

		if !errors.Is(err, sql.ErrNoRows) {
			return 0, err
		}

		// UPDATE не затронул строку: либо кошелька нет, либо недостаточно средств для списания.
		exists, existsErr := r.walletExists(ctx, id)
		if existsErr != nil {
			return 0, existsErr
		}

		if !exists {
			return 0, ErrWalletNotFound
		}

		if delta < 0 {
			return 0, ErrInsufficientFunds
		}

		// Для положительного delta отсутствие обновлённой строки при существующем кошельке не является ожидаемым результатом.
		return 0, errors.New("wallet balance update affected no rows")
	}

	return balance, nil
}

// Проверяет существование кошелька.
// Используется только при отсутствии обновлённой строки в ChangeBalance.
func (r *WalletRepository) walletExists(ctx context.Context, id string) (bool, error) {

	var exists bool

	err := r.db.QueryRowContext(
		ctx,
		"SELECT EXISTS(SELECT 1 FROM wallets WHERE id = $1)",
		id,
	).Scan(&exists)

	if err != nil {
		return false, err
	}

	return exists, nil
}

// GetBalance возвращает текущий баланс кошелька.
func (r *WalletRepository) GetBalance(ctx context.Context, id string) (int64, error) {
	var balance int64

	err := r.db.QueryRowContext(
		ctx,
		"SELECT balance FROM wallets WHERE id = $1",
		id,
	).Scan(&balance)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, ErrWalletNotFound
		}

		return 0, err
	}

	return balance, nil
}
