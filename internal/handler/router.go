package handler

import (
	"net/http"
)

func (h *Handler) Routes() http.Handler {

	mux := http.NewServeMux()
	// {$} чтобы обработать только корневой путь /
	mux.HandleFunc("GET /{$}", h.indexHandler)
	mux.HandleFunc("POST /api/v1/wallet", h.changeWalletBalanceHandler)
	// В ТЗ параметр именуется как, однако я предпочел имнеовать id вместо WALLET_UUID,
	// если у меня есть свобода действий здесь в принятии решений
	mux.HandleFunc("GET /api/v1/wallets/{id}", h.getWalletHandler)
	// Те же маршруты без метода нужны, чтобы отдавать 405 в едином JSON-формате
	mux.HandleFunc("/api/v1/wallet", methodNotAllowed(http.MethodPost))
	mux.HandleFunc("/api/v1/wallets/{id}", methodNotAllowed(http.MethodGet))
	// Всё остальное 404 в едином JSON-формате
	mux.HandleFunc("/", h.notFoundHandler)

	return mux
}

func methodNotAllowed(allowed string) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Allow", allowed)
		writeError(w, http.StatusMethodNotAllowed, CodeMethodNotAllowed, "Method not allowed")
	}
}

func (h *Handler) notFoundHandler(w http.ResponseWriter, r *http.Request) {
	writeError(w, http.StatusNotFound, CodeNotFound, "Not found")
}
