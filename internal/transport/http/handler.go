package http

import (
	"context"
	"encoding/json"
	"net/http"
	"uuid"

	"github.com/gmalka/walletTest/internal/models"
)

const (
	deposit  = "DEPOSIT"
	withdraw = "WITHDRAW"


type WalletHandler struct {
	service WallerService
}

func (h *WalletHandler) UpdateBalance(w http.ResponseWriter, r *http.Request) {
	var req models.WalletRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, models.ErrorResponse{
			Message: "Invalid request body",
		})
		return
	}

	id, err := uuid.Parse(req.WalletID)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, models.ErrorResponse{
			Message: "Invalid wallet ID",
		})
		return
	}

	switch req.OperationType {
	case deposit:
		err = h.service.Deposit(r.Context(), id, req.Amount)
	case withdraw:
		err = h.service.Withdraw(r.Context(), id, req.Amount)
	default:
		writeJSON(w, http.StatusBadRequest, models.ErrorResponse{
			Message: "Invalid operation type",
		})
		return
	}

	if err != nil {
		writeError(w, err)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (h *WalletHandler) GetBalance(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, models.ErrorResponse{
			Message: "Invalid wallet ID",
		})
		return
	}

	balance, err := h.service.GetBalance(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, models.BalanceResponse{
		Balance: balance,
	})
}

func NewWalletHandler(service WallerService) *WalletHandler {
	return &WalletHandler{
		service: service,
	}
}
