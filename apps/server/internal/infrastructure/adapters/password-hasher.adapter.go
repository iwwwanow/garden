package adapters

import (
	"golang.org/x/crypto/bcrypt"

	"github.com/iwwwanow/garden/apps/server/internal/application/ports"
)

type BcryptHasher struct{}

var _ ports.PasswordHasher = BcryptHasher{}

func NewBcryptHasher() BcryptHasher { return BcryptHasher{} }

func (BcryptHasher) Hash(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

func (BcryptHasher) Compare(hash, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}
