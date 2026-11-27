package wallet

import (
	"context"
	"net/http"
	"uuid"

	"github.com/gmalka/walletTest/internal/errorcustom"
	"github.com/gmalka/walletTest/internal/models"
)

type WalletService struct {
	storage storage
}

func (w *WalletService) UpdateBalance(ctx context.Context, id uuid.UUID, operation models.Operation, amount int64) error {
	if amount == 0 {
		return errorcustom.ZeroAmount.WithMsg("can't UpdateBalance").WithCode(http.StatusBadRequest)
	}
	if amount < 0 {
		return errorcustom.NegativeAmount.WithMsg("can't UpdateBalance").WithCode(http.StatusBadRequest)
	}

	switch operation {
	case models.OperationDeposit:
		return w.storage.Deposit(ctx, id, amount)
	case models.OperationWithdraw:
		return w.storage.Withdraw(ctx, id, amount)
	default:
		return errorcustom.InvalidOperationType.WithMsg("can't UpdateBalance").WithCode(http.StatusBadRequest)
	}
}

func (w *WalletService) GetBalance(ctx context.Context, id uuid.UUID) (int64, error) {
	return w.storage.GetBalance(ctx, id)
}

func NewWalletStorage(storage storage) *WalletService {
	return &WalletService{
		storage: storage,
	}
}
