package wallet

import (
	"context"
	"net/http"
	"uuid"

	"github.com/gmalka/walletTest/internal/errorcustom"
	"github.com/gmalka/walletTest/internal/models"
	"github.com/rs/zerolog/log"
)

type WalletService struct {
	storage storage
}

func (w *WalletService) UpdateBalance(ctx context.Context, id uuid.UUID, operation string, amount int64) error {
	log.Debug().Str("id", id.String()).Str("operation", operation).Int64("amount", amount).Msg("Start UpdateBalance")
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
	log.Debug().Str("id", id.String()).Msg("Start GetBalance")

	return w.storage.GetBalance(ctx, id)
}

func NewWalletStorage(storage storage) *WalletService {
	return &WalletService{
		storage: storage,
	}
}
