package http

import (
	"encoding/json"
	"net/http"
	"uuid"

	"github.com/gmalka/walletTest/internal/errorcustom"
	"github.com/gmalka/walletTest/internal/models"
)

type WalletHandler struct {
	service WallerService
}

func (h *WalletHandler) UpdateBalance(w http.ResponseWriter, r *http.Request) {
	var req models.WalletRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, errorcustom.InvalidRequestBody.WithCause(err).WithCode(http.StatusBadRequest))
		return
	}

	id, err := uuid.Parse(req.WalletID)
	if err != nil {
		writeError(w, errorcustom.InvalidWalletID.WithCause(err).WithCode(http.StatusBadRequest))
		return
	}

	if err := h.service.UpdateBalance(r.Context(), id, req.OperationType, req.Amount); err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, models.MessageResponse{Message: "OK"})
}

func (h *WalletHandler) GetBalance(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, errorcustom.InvalidWalletID.WithCause(err).WithCode(http.StatusBadRequest))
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

func (h *WalletHandler) Ready(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, nil)
	return
}

func NewWalletHandler(service WallerService) *WalletHandler {
	return &WalletHandler{
		service: service,
	}
}
