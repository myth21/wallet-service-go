package integration

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"

	"wallet-service-go/internal/repository"
)

func TestRepositoryChangeBalance(t *testing.T) {
	db := openTestDB(t)
	repo := repository.NewWalletRepository(db)
	ctx := context.Background()

	t.Run("deposit and withdraw", func(t *testing.T) {
		id := createWallet(t, db, 1000)

		balance, err := repo.ChangeBalance(ctx, id, 500)
		if err != nil {
			t.Fatalf("deposit: %v", err)
		}
		if balance != 1500 {
			t.Fatalf("balance after deposit = %d, want 1500", balance)
		}

		balance, err = repo.ChangeBalance(ctx, id, -1500)
		if err != nil {
			t.Fatalf("withdraw: %v", err)
		}
		if balance != 0 {
			t.Fatalf("balance after withdraw = %d, want 0", balance)
		}

		balance, err = repo.GetBalance(ctx, id)
		if err != nil {
			t.Fatalf("get balance: %v", err)
		}
		if balance != 0 {
			t.Fatalf("stored balance = %d, want 0", balance)
		}
	})

	t.Run("insufficient funds", func(t *testing.T) {
		id := createWallet(t, db, 100)

		_, err := repo.ChangeBalance(ctx, id, -101)
		if !errors.Is(err, repository.ErrInsufficientFunds) {
			t.Fatalf("error = %v, want ErrInsufficientFunds", err)
		}

		if balance := currentBalance(t, db, id); balance != 100 {
			t.Fatalf("balance after failed withdraw = %d, want 100", balance)
		}
	})

	t.Run("wallet not found", func(t *testing.T) {
		id := uuid.NewString()

		if _, err := repo.ChangeBalance(ctx, id, 1); !errors.Is(err, repository.ErrWalletNotFound) {
			t.Fatalf("ChangeBalance error = %v, want ErrWalletNotFound", err)
		}
		if _, err := repo.GetBalance(ctx, id); !errors.Is(err, repository.ErrWalletNotFound) {
			t.Fatalf("GetBalance error = %v, want ErrWalletNotFound", err)
		}
	})

	t.Run("check constraint rejects negative balance", func(t *testing.T) {
		id := createWallet(t, db, 0)

		_, err := db.ExecContext(ctx, "UPDATE wallets SET balance = -1 WHERE id = $1", id)
		if err == nil {
			t.Fatal("expected CHECK constraint violation, got nil")
		}
	})
}

func TestHTTPAPI(t *testing.T) {
	db := openTestDB(t)
	srv := newTestServer(t, db)
	client := &http.Client{Timeout: 10 * time.Second}

	id := createWallet(t, db, 1000)

	t.Run("get balance", func(t *testing.T) {
		status, body := doJSON(t, client, http.MethodGet, srv.URL+"/api/v1/wallets/"+id, "")
		if status != http.StatusOK {
			t.Fatalf("status = %d, want 200; error = %+v", status, body.Error)
		}
		if body.Data.WalletID != id {
			t.Errorf("walletId = %q, want %q", body.Data.WalletID, id)
		}
		if body.Data.Balance != 1000 {
			t.Errorf("balance = %d, want 1000", body.Data.Balance)
		}
	})

	t.Run("deposit", func(t *testing.T) {
		status, body := doJSON(
			t,
			client,
			http.MethodPost,
			srv.URL+"/api/v1/wallet",
			changeBalanceBody(id, "DEPOSIT", 250),
		)
		if status != http.StatusOK {
			t.Fatalf("status = %d, want 200; error = %+v", status, body.Error)
		}
		if body.Data.Balance != 1250 {
			t.Errorf("balance = %d, want 1250", body.Data.Balance)
		}
	})

	t.Run("withdraw to zero", func(t *testing.T) {
		status, body := doJSON(
			t,
			client,
			http.MethodPost,
			srv.URL+"/api/v1/wallet",
			changeBalanceBody(id, "WITHDRAW", 1250),
		)
		if status != http.StatusOK {
			t.Fatalf("status = %d, want 200; error = %+v", status, body.Error)
		}
		if body.Data.Balance != 0 {
			t.Errorf("balance = %d, want 0", body.Data.Balance)
		}
	})

	t.Run("insufficient funds", func(t *testing.T) {
		status, body := doJSON(
			t,
			client,
			http.MethodPost,
			srv.URL+"/api/v1/wallet",
			changeBalanceBody(id, "WITHDRAW", 1),
		)
		if status != http.StatusConflict {
			t.Fatalf("status = %d, want 409", status)
		}
		if body.Error.Code != "INSUFFICIENT_FUNDS" {
			t.Errorf("error code = %q, want INSUFFICIENT_FUNDS", body.Error.Code)
		}
	})

	t.Run("wallet not found", func(t *testing.T) {
		missing := uuid.NewString()

		status, body := doJSON(t, client, http.MethodGet, srv.URL+"/api/v1/wallets/"+missing, "")
		if status != http.StatusNotFound {
			t.Fatalf("status = %d, want 404", status)
		}
		if body.Error.Code != "WALLET_NOT_FOUND" {
			t.Errorf("error code = %q, want WALLET_NOT_FOUND", body.Error.Code)
		}
	})

	t.Run("invalid wallet id", func(t *testing.T) {
		status, body := doJSON(t, client, http.MethodGet, srv.URL+"/api/v1/wallets/not-a-uuid", "")
		if status != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400", status)
		}
		if body.Error.Code != "INVALID_WALLET_ID" {
			t.Errorf("error code = %q, want INVALID_WALLET_ID", body.Error.Code)
		}
	})

	t.Run("unknown operation type", func(t *testing.T) {
		status, body := doJSON(
			t,
			client,
			http.MethodPost,
			srv.URL+"/api/v1/wallet",
			changeBalanceBody(id, "TRANSFER", 1),
		)
		if status != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400", status)
		}
		if body.Error.Code != "INVALID_OPERATION_TYPE" {
			t.Errorf("error code = %q, want INVALID_OPERATION_TYPE", body.Error.Code)
		}
	})

	if balance := currentBalance(t, db, id); balance != 0 {
		t.Fatalf("final balance = %d, want 0", balance)
	}
}
