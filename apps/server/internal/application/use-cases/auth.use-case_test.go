package usecases_test

import (
	"context"
	"errors"
	"testing"

	"github.com/iwwwanow/garden/apps/server/internal/application/repositories/mock"
	"github.com/iwwwanow/garden/apps/server/internal/application/use-cases"
	"github.com/iwwwanow/garden/apps/server/internal/domain"
)

func TestRegisterAndLogin(t *testing.T) {
	users := mock.NewUserRepo()
	seeds := mock.NewSeedRepo()
	clock := fixedClockAt(2026, 12, 21)
	register := usecases.NewRegisterUseCase(mock.NewTxManager(), users, seeds, fakeHasher{}, clock)
	login := usecases.NewLoginUseCase(users, fakeHasher{}, fakeTokens{})

	user, err := register.Execute(context.Background(), "alice", "password", "Alice")
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	if user.ID == 0 || user.Username != "alice" {
		t.Fatalf("unexpected user: %+v", user)
	}
	if got := seeds.Quantity(user.ID, 1); got != 1 {
		t.Fatalf("starter rose seed: want 1, got %d", got)
	}
	if got := seeds.Quantity(user.ID, 2); got != 0 {
		t.Fatalf("unexpected non-starter seed: %d", got)
	}
	if _, err := register.Execute(context.Background(), "alice", "other", "Other"); !errors.Is(err, domain.ErrUsernameTaken) {
		t.Fatalf("want ErrUsernameTaken, got %v", err)
	}

	token, logged, err := login.Execute(context.Background(), "alice", "password")
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	if token == "" || logged.ID != user.ID {
		t.Fatalf("unexpected login result: token=%q user=%+v", token, logged)
	}
	if _, _, err := login.Execute(context.Background(), "alice", "wrong"); !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Fatalf("want ErrInvalidCredentials, got %v", err)
	}
	if _, _, err := login.Execute(context.Background(), "nobody", "password"); !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Fatalf("want ErrInvalidCredentials, got %v", err)
	}
}
