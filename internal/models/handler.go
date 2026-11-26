package models

type WalletRequest struct {
	WalletID      string `json:"valletId"`
	OperationType string `json:"operationType"`
	Amount        int64  `json:"amount"`
}

type BalanceResponse struct {
	Balance int64 `json:"balance"`
}

type ErrorResponse struct {
	Message string `json:"message"`
}
