package service

import "errors"

// Ошибки валидации бизнес-правил
var (
	ErrInvalidOperation = errors.New("invalid operation")
	ErrInvalidAmount    = errors.New("invalid amount")
)
