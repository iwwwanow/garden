package domain

import "errors"

var (
	ErrNotFound              = errors.New("not found")
	ErrConflict              = errors.New("conflict")
	ErrForbidden             = errors.New("forbidden")
	ErrUsernameTaken         = errors.New("username already taken")
	ErrInvalidCredentials    = errors.New("invalid username or password")
	ErrAlreadyWatered        = errors.New("already watered today")
	ErrFlowerDried           = errors.New("flower is dried")
	ErrFlowerNotDried        = errors.New("only dried flowers can be hidden")
	ErrAlreadyRequested      = errors.New("watering already requested today for this flower")
	ErrCannotRequestFromSelf = errors.New("cannot request seeds from yourself")
	ErrMaxFlowers            = errors.New("max 64 active flowers reached")
	ErrInsufficientSeeds     = errors.New("insufficient seeds")
	ErrPlantLimitReached     = errors.New("only 1 flower can be planted per day")
	ErrInvalidQuantity       = errors.New("quantity must be positive")
	ErrInvalidTab            = errors.New("invalid leaderboard tab")
)
