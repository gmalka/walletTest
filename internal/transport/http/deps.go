package http

import (
	"context"
	"uuid"
)

//go:generate mockgen -source=deps.go -destination=mock_test.go -package=http

type WallerService interface {
	UpdateBalance(ctx context.Context, id uuid.UUID, operation string, amount int64) error
	GetBalance(ctx context.Context, id uuid.UUID) (int64, error)
}
