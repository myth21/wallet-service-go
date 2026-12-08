package model

import "errors"

// Доменные ошибки уровня модели: их возвращает service, а handler маппит в HTTP-коды.
// repository и service не должны зависеть друг от друга из-за общих ошибок, поэтому объявления живут здесь.
var ErrWalletNotFound = errors.New("wallet not found")
var ErrInsufficientFunds = errors.New("insufficient funds")
