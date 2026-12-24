package adapters

import (
	"crypto/rand"
	"encoding/hex"

	"github.com/iwwwanow/garden/apps/server/internal/application/ports"
)

type CryptoIDGenerator struct{}

var _ ports.IDGenerator = CryptoIDGenerator{}

func NewCryptoIDGenerator() CryptoIDGenerator { return CryptoIDGenerator{} }

func (CryptoIDGenerator) NewID() string {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "fallback-id"
	}
	return hex.EncodeToString(buf)
}
