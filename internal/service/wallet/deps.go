package wallet

import (
	"context"
	"uuid"
)

//go:generate mockgen -source=deps.go -destination=mock_test.go -package=wallet

type storage interface {
	Deposit(ctx context.Context, id uuid.UUID, amount int64) error
	Withdraw(ctx context.Context, id uuid.UUID, amount int64) error
	GetBalance(ctx context.Context, id uuid.UUID) (int64, error)
}
