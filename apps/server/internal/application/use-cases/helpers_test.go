package usecases_test

import (
	"context"
	"errors"
	"time"

	"github.com/iwwwanow/garden/apps/server/internal/application/ports"
	"github.com/iwwwanow/garden/apps/server/internal/domain"
)

type fixedClock struct {
	now time.Time
}

var _ ports.Clock = (*fixedClock)(nil)

func newFixedClock(t time.Time) *fixedClock { return &fixedClock{now: t} }

func (c *fixedClock) Now() time.Time { return c.now }

func (c *fixedClock) Today() time.Time {
	u := c.now.UTC()
	return time.Date(u.Year(), u.Month(), u.Day(), 0, 0, 0, 0, time.UTC)
}

type fakeHasher struct{}

var _ ports.PasswordHasher = fakeHasher{}

func (fakeHasher) Hash(password string) (string, error) { return "hash:" + password, nil }
func (fakeHasher) Compare(hash, password string) error {
	if hash != "hash:"+password {
		return errors.New("mismatch")
	}
	return nil
}

type fakeTokens struct{}

var _ ports.TokenService = fakeTokens{}

func (fakeTokens) Issue(userID int) (string, error) { return "token-for-user", nil }
func (fakeTokens) Verify(string) (int, error)       { return 1, nil }

type fakeLogger struct{ entries int }

var _ ports.Logger = (*fakeLogger)(nil)

func (l *fakeLogger) Info(string, ...any)  { l.entries++ }
func (l *fakeLogger) Error(string, ...any) { l.entries++ }

func fixedClockAt(y int, m time.Month, d int) *fixedClock {
	return newFixedClock(time.Date(y, m, d, 12, 0, 0, 0, time.UTC))
}

var _ = context.Background
var _ = domain.ErrNotFound
