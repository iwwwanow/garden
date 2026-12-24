package usecases_test

import (
	"context"
	"errors"
	"testing"

	"github.com/iwwwanow/garden/apps/server/internal/application/repositories/mock"
	"github.com/iwwwanow/garden/apps/server/internal/application/use-cases"
	"github.com/iwwwanow/garden/apps/server/internal/domain"
)

func TestUserFlowers_HiddenForOthersOnly(t *testing.T) {
	ctx := context.Background()
	ufRepo := mock.NewUserFlowerRepo()
	clock := fixedClockAt(2026, 12, 21)
	uf, _ := ufRepo.Create(ctx, 1, 1, clock.Now().AddDate(0, 0, -2))
	uf.IsDried = true
	uf.IsHidden = true
	uc := usecases.NewGetUserFlowersUseCase(ufRepo)

	for _, tc := range []struct {
		name   string
		viewer int
		want   int
	}{
		{"owner sees hidden", 1, 1},
		{"other does not see hidden", 2, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			list, err := uc.Execute(ctx, 1, tc.viewer)
			if err != nil {
				t.Fatalf("execute: %v", err)
			}
			if len(list) != tc.want {
				t.Fatalf("len=%d want=%d", len(list), tc.want)
			}
		})
	}
}

func TestHerbariumGetAndVisibility(t *testing.T) {
	ctx := context.Background()
	ufRepo := mock.NewUserFlowerRepo()
	clock := fixedClockAt(2026, 12, 21)

	dried, _ := ufRepo.Create(ctx, 1, 1, clock.Now().AddDate(0, 0, -2))
	active, _ := ufRepo.Create(ctx, 1, 1, clock.Now())
	_ = ufRepo.SetDried(ctx, dried.ID, clock.Today())
	_ = ufRepo.SetHidden(ctx, dried.ID, true)

	getUC := usecases.NewGetHerbariumFlowerUseCase(ufRepo)
	if _, err := getUC.Execute(ctx, dried.ID, 2); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("hidden non-owner: want ErrNotFound, got %v", err)
	}
	if got, err := getUC.Execute(ctx, dried.ID, 1); err != nil || !got.IsHidden {
		t.Fatalf("owner get: got=%+v err=%v", got, err)
	}

	visUC := usecases.NewUpdateHerbariumVisibilityUseCase(mock.NewTxManager(), ufRepo)
	if _, err := visUC.Execute(ctx, 2, dried.ID, false); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("non-owner visibility: want ErrForbidden, got %v", err)
	}
	if _, err := visUC.Execute(ctx, 1, active.ID, true); !errors.Is(err, domain.ErrFlowerNotDried) {
		t.Fatalf("active visibility: want ErrFlowerNotDried, got %v", err)
	}
	updated, err := visUC.Execute(ctx, 1, dried.ID, false)
	if err != nil || updated.IsHidden {
		t.Fatalf("unhide: got=%+v err=%v", updated, err)
	}
}

func TestRequestWatering(t *testing.T) {
	ctx := context.Background()
	ufRepo := mock.NewUserFlowerRepo()
	userRepo := mock.NewUserRepo()
	flowers := mock.NewFlowerRepo(&domain.Flower{ID: 1, Season: 1, ImagePath: "flowers/season1_rose.png"})
	notifications := mock.NewNotificationRepo()
	requests := mock.NewWateringRequestRepo()
	clock := fixedClockAt(2026, 12, 21)

	for _, name := range []string{"owner", "asker", "other"} {
		_, _ = userRepo.Create(ctx, name, "h", name, clock.Now())
	}
	uf, _ := ufRepo.Create(ctx, 1, 1, clock.Now().AddDate(0, 0, -1))

	uc := usecases.NewRequestWateringUseCase(mock.NewTxManager(), ufRepo, flowers, requests, userRepo, notifications, clock)
	if err := uc.Execute(ctx, uf.ID, 2); err != nil {
		t.Fatalf("request: %v", err)
	}
	if notifications.OfType(1, "watering_requested") == nil || notifications.OfType(3, "watering_requested") == nil {
		t.Fatal("expected watering_requested notifications for owner and other user")
	}
	if notifications.OfType(2, "watering_requested") != nil {
		t.Fatal("requester must not receive notification")
	}
	if err := uc.Execute(ctx, uf.ID, 2); !errors.Is(err, domain.ErrAlreadyRequested) {
		t.Fatalf("repeat request: want ErrAlreadyRequested, got %v", err)
	}
	_ = ufRepo.SetDried(ctx, uf.ID, clock.Today())
	if err := uc.Execute(ctx, uf.ID, 3); !errors.Is(err, domain.ErrFlowerDried) {
		t.Fatalf("dried flower request: want ErrFlowerDried, got %v", err)
	}
}

func TestRequestSeeds(t *testing.T) {
	ctx := context.Background()
	userRepo := mock.NewUserRepo()
	flowers := mock.NewFlowerRepo(&domain.Flower{ID: 1, Season: 1, ImagePath: "flowers/season1_rose.png"})
	notifications := mock.NewNotificationRepo()
	clock := fixedClockAt(2026, 12, 21)
	_, _ = userRepo.Create(ctx, "alice", "h", "Alice", clock.Now())
	_, _ = userRepo.Create(ctx, "bob", "h", "Bob", clock.Now())

	uc := usecases.NewRequestSeedsUseCase(userRepo, flowers, notifications, clock)
	if err := uc.Execute(ctx, 2, "alice", 1); err != nil {
		t.Fatalf("request seeds: %v", err)
	}
	n := notifications.OfType(1, "seeds_requested")
	if n == nil {
		t.Fatal("expected seeds_requested notification for alice")
	}
	if err := uc.Execute(ctx, 1, "alice", 1); !errors.Is(err, domain.ErrCannotRequestFromSelf) {
		t.Fatalf("self request: want ErrCannotRequestFromSelf, got %v", err)
	}
	if err := uc.Execute(ctx, 2, "nobody", 1); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("missing user: want ErrNotFound, got %v", err)
	}
}

func TestLeaderboardUseCase(t *testing.T) {
	ctx := context.Background()
	userRepo := mock.NewUserRepo()
	clock := fixedClockAt(2026, 12, 21)
	_, _ = userRepo.Create(ctx, "alice", "h", "Alice", clock.Now())
	_, _ = userRepo.Create(ctx, "bob", "h", "Bob", clock.Now())
	_ = userRepo.AddFD(ctx, 1, 10)
	_ = userRepo.AddFD(ctx, 2, 5)

	uc := usecases.NewLeaderboardUseCase(userRepo, clock)
	entries, err := uc.Execute(ctx, "fd", 10, 0)
	if err != nil {
		t.Fatalf("fd: %v", err)
	}
	if len(entries) != 2 || entries[0].Username != "alice" || entries[0].Rank != 1 || entries[0].Score != 10 {
		t.Fatalf("unexpected fd entries: %+v", entries)
	}
	if _, err := uc.Execute(ctx, "unknown", 10, 0); !errors.Is(err, domain.ErrInvalidTab) {
		t.Fatalf("want ErrInvalidTab, got %v", err)
	}
}
