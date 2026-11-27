package wallet

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"uuid"

	"github.com/gmalka/walletTest/internal/errorcustom"
	"github.com/gmalka/walletTest/internal/models"
	"go.uber.org/mock/gomock"
)

func TestWalletService_UpdateBalance(t *testing.T) {
	ctx := context.Background()
	id := uuid.New()
	notEnoughMoney := errorcustom.NotEnoughtMoney.WithCode(http.StatusConflict)
	tests := []struct {
		name      string
		operation models.Operation
		amount    int64
		mockFunc  func(storage *Mockstorage)
		wantErr   error
	}{
		{
			name:      "OK: deposit",
			operation: models.OperationDeposit,
			amount:    100,
			mockFunc: func(storage *Mockstorage) {
				storage.EXPECT().Deposit(ctx, id, int64(100)).Return(nil)
			},
		},
		{
			name:      "OK: withdraw",
			operation: models.OperationWithdraw,
			amount:    25,
			mockFunc: func(storage *Mockstorage) {
				storage.EXPECT().Withdraw(ctx, id, int64(25)).Return(nil)
			},
		},
		{
			name:      "ERROR: unknown operation",
			operation: "UNKNOWN",
			amount:    100,
			wantErr:   errorcustom.InvalidOperationType.WithMsg("can't UpdateBalance").WithCode(http.StatusBadRequest),
		},
		{
			name:    "ERROR: missing operation and amount",
			wantErr: errorcustom.ZeroAmount.WithMsg("can't UpdateBalance").WithCode(http.StatusBadRequest),
		},
		{
			name:      "ERROR: deposit zero amount",
			operation: models.OperationDeposit,
			wantErr:   errorcustom.ZeroAmount.WithMsg("can't UpdateBalance").WithCode(http.StatusBadRequest),
		},
		{
			name:      "ERROR: deposit negative amount",
			operation: models.OperationDeposit,
			amount:    -1,
			wantErr:   errorcustom.NegativeAmount.WithMsg("can't UpdateBalance").WithCode(http.StatusBadRequest),
		},
		{
			name:      "ERROR: withdraw zero amount",
			operation: models.OperationWithdraw,
			wantErr:   errorcustom.ZeroAmount.WithMsg("can't UpdateBalance").WithCode(http.StatusBadRequest),
		},
		{
			name:      "ERROR: withdraw negative amount",
			operation: models.OperationWithdraw,
			amount:    -1,
			wantErr:   errorcustom.NegativeAmount.WithMsg("can't UpdateBalance").WithCode(http.StatusBadRequest),
		},
		{
			name:      "ERROR: insufficient funds",
			operation: models.OperationWithdraw,
			amount:    100,
			mockFunc: func(storage *Mockstorage) {
				storage.EXPECT().Withdraw(ctx, id, int64(100)).Return(notEnoughMoney)
			},
			wantErr: notEnoughMoney,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			storage := NewMockstorage(ctrl)
			if tt.mockFunc != nil {
				tt.mockFunc(storage)
			}

			service := NewWalletStorage(storage)
			if err := service.UpdateBalance(ctx, id, tt.operation, tt.amount); !errors.Is(err, tt.wantErr) {
				t.Errorf("UpdateBalance() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestWalletService_GetBalance(t *testing.T) {
	ctx := context.Background()
	id := uuid.New()
	const want int64 = 125
	ctrl := gomock.NewController(t)
	storage := NewMockstorage(ctrl)
	storage.EXPECT().GetBalance(ctx, id).Return(want, nil)

	service := NewWalletStorage(storage)
	balance, err := service.GetBalance(ctx, id)
	if err != nil {
		t.Fatalf("GetBalance() error = %v", err)
	}
	if balance != want {
		t.Errorf("GetBalance() = %d, want %d", balance, want)
	}
}
