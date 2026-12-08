package model

type OperationType string

const (
	OperationDeposit  OperationType = "DEPOSIT"
	OperationWithdraw OperationType = "WITHDRAW"
)

type Operation struct {
	ID       string        `json:"id"`
	WalletID string        `json:"wallet_id"`
	Amount   int64         `json:"amount"`
	Type     OperationType `json:"operation_type"`
}
