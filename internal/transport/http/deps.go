package http

import (
	"context"
	"uuid"
)

type WallerService interface {
	Deposit(ctx context.Context, id uuid.UUID, amount int64) error
	Withdraw(ctx context.Context, id uuid.UUID, amount int64) error
	GetBalance(ctx context.Context, id uuid.UUID) (int64, error)
}
