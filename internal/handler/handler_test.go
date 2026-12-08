package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"wallet-service-go/internal/repository"
	"wallet-service-go/internal/service"
)

// Тестовый репозиторий. PostgreSQL не требуется.
type fakeWalletRepository struct {
	changeBalanceFunc func(ctx context.Context, id string, delta int64) (int64, error)
	getBalanceFunc    func(ctx context.Context, id string) (int64, error)
}

func (f *fakeWalletRepository) ChangeBalance(
	ctx context.Context,
	id string,
	delta int64,
) (int64, error) {
	return f.changeBalanceFunc(ctx, id, delta)
}

func (f *fakeWalletRepository) GetBalance(
	ctx context.Context,
	id string,
) (int64, error) {
	return f.getBalanceFunc(ctx, id)
}

// Создаём Handler с настоящим сервисом и тестовым репозиторием.
func newTestHandler(repo *fakeWalletRepository) *Handler {
	s := service.NewWalletService(repo)
	return NewHandler(s)
}

const testWalletID = "550e8400-e29b-41d4-a716-446655440000"

// Структура для проверки JSON-ответа.
type testResponse struct {
	Data struct {
		WalletID string `json:"walletId"`
		Balance  int64  `json:"balance"`
	} `json:"data"`

	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

// Проверяем POST /api/v1/wallet.
func TestChangeWalletBalanceHandler(t *testing.T) {
	dbError := errors.New("database connection failed")

	tests := []struct {
		name           string
		body           string
		contentType    string
		repoBalance    int64
		repoError      error
		wantStatus     int
		wantErrorCode  string
		wantBalance    int64
		wantRepoCalled bool
	}{
		{
			name:           "successful deposit",
			body:           `{"walletId":"` + testWalletID + `","operationType":"DEPOSIT","amount":100}`,
			contentType:    "application/json",
			repoBalance:    1100,
			wantStatus:     http.StatusOK,
			wantBalance:    1100,
			wantRepoCalled: true,
		},
		{
			name:           "successful withdraw",
			body:           `{"walletId":"` + testWalletID + `","operationType":"WITHDRAW","amount":100}`,
			contentType:    "application/json",
			repoBalance:    900,
			wantStatus:     http.StatusOK,
			wantBalance:    900,
			wantRepoCalled: true,
		},
		{
			name:          "invalid JSON",
			body:          `{"walletId":`,
			contentType:   "application/json",
			wantStatus:    http.StatusBadRequest,
			wantErrorCode: CodeInvalidJSON,
		},
		{
			name:          "additional JSON data",
			body:          `{"walletId":"` + testWalletID + `","operationType":"DEPOSIT","amount":100} {}`,
			contentType:   "application/json",
			wantStatus:    http.StatusBadRequest,
			wantErrorCode: CodeInvalidJSON,
		},
		{
			name:          "unsupported content type",
			body:          `{}`,
			contentType:   "text/plain",
			wantStatus:    http.StatusUnsupportedMediaType,
			wantErrorCode: CodeUnsupportedMediaType,
		},
		{
			name:          "missing wallet ID",
			body:          `{"operationType":"DEPOSIT","amount":100}`,
			contentType:   "application/json",
			wantStatus:    http.StatusBadRequest,
			wantErrorCode: CodeInvalidWalletID,
		},
		{
			name:          "missing operation type",
			body:          `{"walletId":"` + testWalletID + `","amount":100}`,
			contentType:   "application/json",
			wantStatus:    http.StatusBadRequest,
			wantErrorCode: CodeInvalidOperationType,
		},
		{
			name:          "missing amount",
			body:          `{"walletId":"` + testWalletID + `","operationType":"DEPOSIT"}`,
			contentType:   "application/json",
			wantStatus:    http.StatusBadRequest,
			wantErrorCode: CodeInvalidAmount,
		},
		{
			name:          "null amount",
			body:          `{"walletId":"` + testWalletID + `","operationType":"DEPOSIT","amount":null}`,
			contentType:   "application/json",
			wantStatus:    http.StatusBadRequest,
			wantErrorCode: CodeInvalidAmount,
		},
		{
			name:          "zero amount",
			body:          `{"walletId":"` + testWalletID + `","operationType":"DEPOSIT","amount":0}`,
			contentType:   "application/json",
			wantStatus:    http.StatusBadRequest,
			wantErrorCode: CodeInvalidAmount,
		},
		{
			name:          "negative amount",
			body:          `{"walletId":"` + testWalletID + `","operationType":"DEPOSIT","amount":-100}`,
			contentType:   "application/json",
			wantStatus:    http.StatusBadRequest,
			wantErrorCode: CodeInvalidAmount,
		},
		{
			name:          "incorrect wallet ID",
			body:          `{"walletId":"incorrect-uuid","operationType":"DEPOSIT","amount":100}`,
			contentType:   "application/json",
			wantStatus:    http.StatusBadRequest,
			wantErrorCode: CodeInvalidWalletID,
		},
		{
			name:           "invalid operation type",
			body:           `{"walletId":"` + testWalletID + `","operationType":"TRANSFER","amount":100}`,
			contentType:    "application/json",
			wantStatus:     http.StatusBadRequest,
			wantErrorCode:  CodeInvalidOperationType,
			wantRepoCalled: false,
		},
		{
			name:           "wallet not found",
			body:           `{"walletId":"` + testWalletID + `","operationType":"DEPOSIT","amount":100}`,
			contentType:    "application/json",
			repoError:      repository.ErrWalletNotFound,
			wantStatus:     http.StatusNotFound,
			wantErrorCode:  CodeWalletNotFound,
			wantRepoCalled: true,
		},
		{
			name:           "insufficient funds",
			body:           `{"walletId":"` + testWalletID + `","operationType":"WITHDRAW","amount":100}`,
			contentType:    "application/json",
			repoError:      repository.ErrInsufficientFunds,
			wantStatus:     http.StatusConflict,
			wantErrorCode:  CodeInsufficientFunds,
			wantRepoCalled: true,
		},
		{
			name:           "internal server error",
			body:           `{"walletId":"` + testWalletID + `","operationType":"DEPOSIT","amount":100}`,
			contentType:    "application/json",
			repoError:      dbError,
			wantStatus:     http.StatusInternalServerError,
			wantErrorCode:  CodeInternalError,
			wantRepoCalled: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repoCalled := false

			repo := &fakeWalletRepository{
				changeBalanceFunc: func(
					ctx context.Context,
					id string,
					delta int64,
				) (int64, error) {
					repoCalled = true
					return tt.repoBalance, tt.repoError
				},
				getBalanceFunc: func(
					ctx context.Context,
					id string,
				) (int64, error) {
					return 0, nil
				},
			}

			h := newTestHandler(repo)

			req := httptest.NewRequest(
				http.MethodPost,
				"/api/v1/wallet",
				strings.NewReader(tt.body),
			)
			req.Header.Set("Content-Type", tt.contentType)

			rec := httptest.NewRecorder()

			h.changeWalletBalanceHandler(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf(
					"status = %d, want %d; body: %s",
					rec.Code,
					tt.wantStatus,
					rec.Body.String(),
				)
			}

			if repoCalled != tt.wantRepoCalled {
				t.Errorf(
					"repository called = %v, want %v",
					repoCalled,
					tt.wantRepoCalled,
				)
			}

			var response testResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
				t.Fatalf("invalid JSON response: %v", err)
			}

			if tt.wantErrorCode != "" {
				if response.Error.Code != tt.wantErrorCode {
					t.Errorf(
						"error code = %q, want %q",
						response.Error.Code,
						tt.wantErrorCode,
					)
				}
				return
			}

			if response.Data.Balance != tt.wantBalance {
				t.Errorf(
					"balance = %d, want %d",
					response.Data.Balance,
					tt.wantBalance,
				)
			}

			if response.Data.WalletID != testWalletID {
				t.Errorf(
					"wallet ID = %q, want %q",
					response.Data.WalletID,
					testWalletID,
				)
			}
		})
	}
}

// Проверяем ограничение размера тела запроса.
func TestChangeWalletBalanceHandler_PayloadTooLarge(t *testing.T) {
	repo := &fakeWalletRepository{}
	h := newTestHandler(repo)

	body := strings.Repeat("a", MaxRequestBodySize+1)

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/wallet",
		strings.NewReader(body),
	)
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()

	h.changeWalletBalanceHandler(rec, req)

	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want 413", rec.Code)
	}

	var response testResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("invalid JSON response: %v", err)
	}

	if response.Error.Code != CodePayloadTooLarge {
		t.Errorf(
			"error code = %q, want %q",
			response.Error.Code,
			CodePayloadTooLarge,
		)
	}
}

// Проверяем GET /api/v1/wallets/{id}.
func TestGetWalletHandler(t *testing.T) {
	dbError := errors.New("database connection failed")

	tests := []struct {
		name          string
		walletID      string
		repoBalance   int64
		repoError     error
		wantStatus    int
		wantErrorCode string
		wantBalance   int64
	}{
		{
			name:        "successful get balance",
			walletID:    testWalletID,
			repoBalance: 1500,
			wantStatus:  http.StatusOK,
			wantBalance: 1500,
		},
		{
			name:          "invalid wallet ID",
			walletID:      "incorrect-uuid",
			wantStatus:    http.StatusBadRequest,
			wantErrorCode: CodeInvalidWalletID,
		},
		{
			name:          "wallet not found",
			walletID:      testWalletID,
			repoError:     repository.ErrWalletNotFound,
			wantStatus:    http.StatusNotFound,
			wantErrorCode: CodeWalletNotFound,
		},
		{
			name:          "internal server error",
			walletID:      testWalletID,
			repoError:     dbError,
			wantStatus:    http.StatusInternalServerError,
			wantErrorCode: CodeInternalError,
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
					return 0, nil
				},
				getBalanceFunc: func(
					ctx context.Context,
					id string,
				) (int64, error) {
					return tt.repoBalance, tt.repoError
				},
			}

			h := newTestHandler(repo)

			req := httptest.NewRequest(
				http.MethodGet,
				"/api/v1/wallets/"+tt.walletID,
				nil,
			)

			req.SetPathValue("id", tt.walletID)

			rec := httptest.NewRecorder()

			h.getWalletHandler(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf(
					"status = %d, want %d; body: %s",
					rec.Code,
					tt.wantStatus,
					rec.Body.String(),
				)
			}

			var response testResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
				t.Fatalf("invalid JSON response: %v", err)
			}

			if tt.wantErrorCode != "" {
				if response.Error.Code != tt.wantErrorCode {
					t.Errorf(
						"error code = %q, want %q",
						response.Error.Code,
						tt.wantErrorCode,
					)
				}
				return
			}

			if response.Data.Balance != tt.wantBalance {
				t.Errorf(
					"balance = %d, want %d",
					response.Data.Balance,
					tt.wantBalance,
				)
			}

			if response.Data.WalletID != testWalletID {
				t.Errorf(
					"wallet ID = %q, want %q",
					response.Data.WalletID,
					testWalletID,
				)
			}
		})
	}
}

// Проверяем обработку таймаута.
func TestChangeWalletBalanceHandler_Timeout(t *testing.T) {
	repo := &fakeWalletRepository{
		changeBalanceFunc: func(
			ctx context.Context,
			id string,
			delta int64,
		) (int64, error) {
			return 0, context.DeadlineExceeded
		},
	}

	h := newTestHandler(repo)

	body := `{"walletId":"` + testWalletID + `","operationType":"DEPOSIT","amount":100}`

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/wallet",
		strings.NewReader(body),
	)
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()

	h.changeWalletBalanceHandler(rec, req)

	if rec.Code != http.StatusGatewayTimeout {
		t.Fatalf("status = %d, want 504", rec.Code)
	}

	var response testResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("invalid JSON response: %v", err)
	}

	if response.Error.Code != CodeTimeout {
		t.Errorf(
			"error code = %q, want %q",
			response.Error.Code,
			CodeTimeout,
		)
	}
}
