package model

type Wallet struct {
	ID      string `json:"walletId"`
	Balance int64  `json:"balance"`
}

// Предпоалагаем что model и есть domain-слой

// MaxAmount верхняя граница суммы одной операции
// Защищает от переполнения BIGINT (balance + amount) и от случайных гигантских сумм
// Нижняя граница (amount > 0) проверяется отдельно
const MaxAmount int64 = 1_000_000_000_000
