package usecases_test

import (
	"context"
	"errors"
	"testing"

	"github.com/iwwwanow/garden/apps/server/internal/application/repositories/mock"
	"github.com/iwwwanow/garden/apps/server/internal/application/use-cases"
	"github.com/iwwwanow/garden/apps/server/internal/domain"
)

func TestShareSeeds(t *testing.T) {
	ctx := context.Background()
	s := mock.NewSeedRepo()
	u := mock.NewUserRepo()
	n := mock.NewNotificationRepo()
	clock := fixedClockAt(2026, 12, 21)
	_, _ = u.Create(ctx, "alice", "h", "Alice", clock.Now())
	_, _ = u.Create(ctx, "bob", "h", "Bob", clock.Now())
	_ = s.Upsert(ctx, 1, 1, 5)
	svc := usecases.NewShareSeedsUseCase(mock.NewTxManager(), s, u, n, clock)

	if err := svc.Execute(ctx, 1, 2, 1, 3); err != nil {
		t.Fatalf("share: %v", err)
	}
	if s.Quantity(1, 1) != 2 || s.Quantity(2, 1) != 3 {
		t.Fatalf("seed quantities: sender=%d recipient=%d", s.Quantity(1, 1), s.Quantity(2, 1))
	}
	if n.OfType(2, "seeds_received") == nil {
		t.Fatal("expected seeds_received notification")
	}
	if err := svc.Execute(ctx, 1, 2, 1, 5); !errors.Is(err, domain.ErrInsufficientSeeds) {
		t.Fatalf("want ErrInsufficientSeeds, got %v", err)
	}
	if err := svc.Execute(ctx, 1, 999, 1, 1); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
	if err := svc.Execute(ctx, 1, 2, 1, 0); !errors.Is(err, domain.ErrInvalidQuantity) {
		t.Fatalf("want ErrInvalidQuantity, got %v", err)
	}
}
