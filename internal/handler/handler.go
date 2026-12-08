package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"time"

	"github.com/google/uuid"

	"wallet-service-go/internal/model"
	"wallet-service-go/internal/service"
)

type Handler struct {
	walletService *service.WalletService
}

func NewHandler(s *service.WalletService) *Handler {
	return &Handler{
		walletService: s,
	}
}

const MaxRequestBodySize = 1_048_576 // 1MB

// Контракт успешного ответа
type WalletResponse struct {
	Data model.Wallet `json:"data"`
}

// Контракт не успешного ответа
type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}

// Часть контракта не успешного ответа с деатлями
type ErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Идентификаторные коды ошибок, на которые может опираться клиент
const (
	CodeInvalidJSON          = "INVALID_JSON"
	CodePayloadTooLarge      = "PAYLOAD_TOO_LARGE"
	CodeUnsupportedMediaType = "UNSUPPORTED_MEDIA_TYPE"
	CodeInvalidWalletID      = "INVALID_WALLET_ID"
	CodeInvalidAmount        = "INVALID_AMOUNT"
	CodeInvalidOperationType = "INVALID_OPERATION_TYPE"
	CodeWalletNotFound       = "WALLET_NOT_FOUND"
	CodeInsufficientFunds    = "INSUFFICIENT_FUNDS"
	CodeMethodNotAllowed     = "METHOD_NOT_ALLOWED"
	CodeNotFound             = "NOT_FOUND"
	CodeTimeout              = "TIMEOUT"
	CodeInternalError        = "INTERNAL_ERROR"
)

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, ErrorResponse{
		Error: ErrorDetail{
			Code:    code,
			Message: message,
		},
	})
}

func writeDecodeError(w http.ResponseWriter, err error) {
	var maxBytesErr *http.MaxBytesError

	if errors.As(err, &maxBytesErr) {
		writeError(w, http.StatusRequestEntityTooLarge, CodePayloadTooLarge, "Payload too large")
		return
	}

	writeError(w, http.StatusBadRequest, CodeInvalidJSON, "Invalid JSON")
}

// Переводит доменные ошибки service в HTTP-коды и коды ошибок
// Неизвестные ошибки считаем внутренними и не раскрываем их клиенту
func writeServiceError(w http.ResponseWriter, err error) {

	switch {
	case errors.Is(err, model.ErrWalletNotFound):
		writeError(w, http.StatusNotFound, CodeWalletNotFound, "Wallet not found")
	case errors.Is(err, service.ErrInvalidOperation):
		writeError(w, http.StatusBadRequest, CodeInvalidOperationType, "Unknown operation type")
	case errors.Is(err, service.ErrInvalidAmount):
		writeError(w, http.StatusBadRequest, CodeInvalidAmount, "Invalid amount")
	case errors.Is(err, model.ErrInsufficientFunds):
		writeError(w, http.StatusConflict, CodeInsufficientFunds, "Insufficient funds")
	default:
		writeError(w, http.StatusInternalServerError, CodeInternalError, "Internal server error")
	}
}

func writeContextError(w http.ResponseWriter, ctx context.Context, err error) bool {

	// Временной дидлайн контекста
	if errors.Is(ctx.Err(), context.DeadlineExceeded) ||
		errors.Is(err, context.DeadlineExceeded) {
		writeError(w, http.StatusGatewayTimeout, CodeTimeout, "Request timeout")
		return true
	}

	if errors.Is(ctx.Err(), context.Canceled) ||
		errors.Is(err, context.Canceled) {
		return true
	}

	return false
}

func (h *Handler) changeWalletBalanceHandler(w http.ResponseWriter, r *http.Request) {

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	// Для одного POST можно оставить проверку в Handler, но архитектурно можно вынести общее правило в middleware при расширении API
	contentType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || contentType != "application/json" {
		writeError(w, http.StatusUnsupportedMediaType, CodeUnsupportedMediaType, "Content-Type must be application/json")
		return
	}

	// Ограничиваем размер тела запроса, превышение лимита будет обнаружено как при чтении основного JSON, так и при проверке дополнительных данных
	// Если длина известна заранее, отвечаем 413 до разбора JSON:
	// иначе невалидный oversized-body успеет дать 400 INVALID_JSON.
	if r.ContentLength > MaxRequestBodySize {
		writeError(w, http.StatusRequestEntityTooLarge, CodePayloadTooLarge, "Payload too large")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, MaxRequestBodySize)

	var req ChangeBalanceRequest
	decoder := json.NewDecoder(r.Body)

	// Читаем основной JSON
	if err := decoder.Decode(&req); err != nil {
		writeDecodeError(w, err)
		return
	}

	// Проверяем, что тело запроса содержит только один JSON-документ
	// Любые дополнительные JSON-объекты или другие данные после него запрещены
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		writeDecodeError(w, err)
		return
	}

	if req.WalletID == "" {
		writeError(w, http.StatusBadRequest, CodeInvalidWalletID, "Param `walletId` is required")
		return
	}

	if req.OperationType == "" {
		writeError(w, http.StatusBadRequest, CodeInvalidOperationType, "Param `operationType` is required")
		return
	}

	// Проверяем, что amount вообще передан
	if req.Amount == nil {
		writeError(w, http.StatusBadRequest, CodeInvalidAmount, "Param `amount` is required")
		return
	}

	if *req.Amount <= 0 || *req.Amount > model.MaxAmount {
		writeError(w, http.StatusBadRequest, CodeInvalidAmount, "Param `amount` must be between 1 and 1000000000000")
		return
	}

	walletID, err := uuid.Parse(req.WalletID)
	if err != nil {
		writeError(w, http.StatusBadRequest, CodeInvalidWalletID, "Incorrect walletId")
		return
	}

	balance, err := h.walletService.ChangeBalance(ctx, walletID.String(), *req.Amount, req.OperationType)
	if err != nil {
		if writeContextError(w, ctx, err) {
			return
		}

		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, WalletResponse{
		Data: model.Wallet{
			ID:      walletID.String(),
			Balance: balance,
		},
	})
}

func (h *Handler) getWalletHandler(w http.ResponseWriter, r *http.Request) {

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	id := r.PathValue("id")
	walletID, err := uuid.Parse(id)
	if err != nil {
		writeError(w, http.StatusBadRequest, CodeInvalidWalletID, "Incorrect walletId")
		return
	}

	balance, err := h.walletService.GetBalance(ctx, walletID.String())
	if err != nil {
		if writeContextError(w, ctx, err) {
			return
		}

		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, WalletResponse{
		Data: model.Wallet{
			ID:      walletID.String(),
			Balance: balance,
		},
	})
}

func (h *Handler) indexHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello, Wallet Service API!")
}
