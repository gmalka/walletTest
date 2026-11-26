package errorcustom

var (
	DbError           = New("Database error")
	ErrWalletNotFound = New("Cant find wallet with such id")
	NotEnoughtMoney   = New("Your wallet does not have enough money")
)
