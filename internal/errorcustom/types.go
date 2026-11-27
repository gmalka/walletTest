package errorcustom

var (
	DbError              = New("Database error")
	ErrWalletNotFound    = New("Cant find wallet with such id")
	NotEnoughtMoney      = New("Your wallet does not have enough money")
	NegativeAmount       = New("Can't use negative amount")
	ZeroAmount           = New("Can't use zero amount")
	InvalidOperationType = New("Invalid operation type")
	InvalidRequestBody   = New("Invalid request body")
	InvalidWalletID      = New("Invalid wallet ID")
)
