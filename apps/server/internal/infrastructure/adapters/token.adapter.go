package adapters

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/iwwwanow/garden/apps/server/internal/application/ports"
	"github.com/iwwwanow/garden/apps/server/internal/domain"
)

type Claims struct {
	UserID int `json:"user_id"`
	jwt.RegisteredClaims
}

type JWTTokenService struct {
	secret []byte
	clock  ports.Clock
	ids    ports.IDGenerator
}

var _ ports.TokenService = (*JWTTokenService)(nil)

func NewJWTTokenService(secret string, clock ports.Clock, ids ports.IDGenerator) *JWTTokenService {
	return &JWTTokenService{secret: []byte(secret), clock: clock, ids: ids}
}

func (s *JWTTokenService) Issue(userID int) (string, error) {
	now := s.clock.Now()
	claims := Claims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        s.ids.NewID(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(30 * 24 * time.Hour)),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.secret)
}

func (s *JWTTokenService) Verify(tokenStr string) (int, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return s.secret, nil
	})
	if err != nil || !token.Valid {
		return 0, domain.ErrInvalidCredentials
	}
	return claims.UserID, nil
}
