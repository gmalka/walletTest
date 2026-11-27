package http

import "net/http"

func (w *WalletHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/wallet", w.UpdateBalance)
	mux.HandleFunc("GET /api/v1/wallets/{id}", w.GetBalance)
	mux.HandleFunc("GET /ready", w.Ready)
}
