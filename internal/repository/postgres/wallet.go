package postgres

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"uuid"

	"github.com/gmalka/walletTest/internal/errorcustom"
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
)

const (
	constraintNegative = "wallets_check_not_negative"
)

type WalletRepository struct {
	db *sqlx.DB
}

func (w *WalletRepository) Deposit(ctx context.Context, id uuid.UUID, amount int64) error {
	_, err := w.db.ExecContext(ctx, "INSERT INTO wallets (id, balance) VALUES($1, $2) ON CONFLICT (id) DO UPDATE SET balance=wallets.balance+$2", id, amount)
    if err != nil {
        return errorcustom.DbError.WithCause(err).WithCode(http.StatusInternalServerError)
    }

    return nil
}

func (w *WalletRepository) Withdraw(ctx context.Context, id uuid.UUID, amount int64) error {
	result, err := w.db.ExecContext(ctx, "UPDATE wallets SET balance=balance-$1 WHERE id=$2", amount, id)
	if err != nil {
		if checkViolation(err, constraintNegative) {
			return errorcustom.NotEnoughtMoney.WithCause(err).WithCode(http.StatusConflict)
		}

		return errorcustom.DbError.WithCause(err).WithCode(http.StatusInternalServerError)
	}

	affectedCount, err := result.RowsAffected()
    if err != nil {
        return errorcustom.DbError.WithCause(err).WithCode(http.StatusInternalServerError)
    }

    if affectedCount == 0 {
        return errorcustom.ErrWalletNotFound.WithCode(http.StatusNotFound)
    }

	return nil
}

func (w *WalletRepository) GetBalance(ctx context.Context, id uuid.UUID) (int64, error) {
	var result int64

	err := w.db.QueryRowContext(ctx, "SELECT balance FROM wallets WHERE id=$1", id).Scan(&result)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, errorcustom.ErrWalletNotFound.WithCause(err).WithCode(http.StatusNotFound)
		}

		return result, errorcustom.DbError.WithCause(err).WithCode(http.StatusInternalServerError)
	}

	return result, nil
}

func NewWalletRepository(db *sqlx.DB) *WalletRepository {
	return &WalletRepository{
		db: db,
	}
}

func checkViolation(err error, constraint string) bool {
	var pqErr *pq.Error

	return errors.As(err, &pqErr) &&
		pqErr.Code == "23514" &&
		pqErr.Constraint == constraint
}
