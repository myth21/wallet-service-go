package handler

type ChangeBalanceRequest struct {
	// В ТЗ указан параметр valletId, я предположил что это опечатка, потому использовал walletId
	// если у меня есть свобода действий здесь в принятии решений
	WalletID      string `json:"walletId"`
	OperationType string `json:"operationType"`
	Amount        *int64 `json:"amount"`
}
