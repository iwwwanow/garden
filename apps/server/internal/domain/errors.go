package domain

import "errors"

var (
	ErrNotFound           = errors.New("not found")
	ErrConflict           = errors.New("conflict")
	ErrUsernameTaken      = errors.New("username already taken")
	ErrInvalidCredentials = errors.New("invalid username or password")
	ErrAlreadyWatered     = errors.New("already watered today")
	ErrFlowerDried        = errors.New("flower is dried")
	ErrMaxFlowers         = errors.New("max 64 active flowers reached")
	ErrInsufficientSeeds  = errors.New("insufficient seeds")
	ErrPlantLimitReached  = errors.New("only 1 flower can be planted per day")
	ErrInvalidQuantity    = errors.New("quantity must be positive")
)
