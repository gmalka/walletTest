package models

type Operation string

const (
	OperationDeposit  Operation = "DEPOSIT"
	OperationWithdraw Operation = "WITHDRAW"
)

type WalletRequest struct {
	WalletID      string    `json:"valletId"`
	OperationType Operation `json:"operationType"`
	Amount        int64     `json:"amount"`
}

type BalanceResponse struct {
	Balance int64 `json:"balance"`
}

type MessageResponse struct {
	Message string `json:"message"`
}
