package usecases_test

import (
	"context"
	"errors"
	"testing"

	"github.com/iwwwanow/garden/apps/server/internal/application/repositories/mock"
	"github.com/iwwwanow/garden/apps/server/internal/application/use-cases"
	"github.com/iwwwanow/garden/apps/server/internal/domain"
)

func TestWater_SuccessAndConflicts(t *testing.T) {
	ctx := context.Background()
	uf := mock.NewUserFlowerRepo()
	w := mock.NewWateringRepo()
	n := mock.NewNotificationRepo()
	clock := fixedClockAt(2026, 12, 21)

	flower, _ := uf.Create(ctx, 1, 1, clock.Now())
	svc := usecases.NewWaterUseCase(mock.NewTxManager(), uf, w, n, clock)

	if err := svc.Execute(ctx, flower.ID, 2); err != nil {
		t.Fatalf("water: %v", err)
	}
	if n.OfType(1, "flower_watered") == nil {
		t.Fatal("expected flower_watered notification for owner")
	}
	if flower.LastWateredAt == nil || !flower.LastWateredAt.Equal(clock.Today()) {
		t.Fatalf("last watered: %v", flower.LastWateredAt)
	}
	if err := svc.Execute(ctx, flower.ID, 2); !errors.Is(err, domain.ErrAlreadyWatered) {
		t.Fatalf("want ErrAlreadyWatered, got %v", err)
	}
	if err := svc.Execute(ctx, 999, 1); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
	_ = uf.SetDried(ctx, flower.ID, clock.Today())
	if err := svc.Execute(ctx, flower.ID, 3); !errors.Is(err, domain.ErrFlowerDried) {
		t.Fatalf("want ErrFlowerDried, got %v", err)
	}
}

func TestWater_SelfNoNotification(t *testing.T) {
	ctx := context.Background()
	uf := mock.NewUserFlowerRepo()
	n := mock.NewNotificationRepo()
	clock := fixedClockAt(2026, 12, 21)
	flower, _ := uf.Create(ctx, 1, 1, clock.Now())

	svc := usecases.NewWaterUseCase(mock.NewTxManager(), uf, mock.NewWateringRepo(), n, clock)
	if err := svc.Execute(ctx, flower.ID, 1); err != nil {
		t.Fatalf("water: %v", err)
	}
	if n.OfType(1, "flower_watered") != nil {
		t.Fatal("no notification expected when owner waters own flower")
	}
}

func TestPlant_SuccessLimitsAndSeeds(t *testing.T) {
	ctx := context.Background()
	uf := mock.NewUserFlowerRepo()
	s := mock.NewSeedRepo()
	flowers := mock.NewFlowerRepo(&domain.Flower{ID: 1, Season: 1, ImagePath: "f.png"})
	clock := fixedClockAt(2026, 12, 21)
	svc := usecases.NewPlantUseCase(mock.NewTxManager(), uf, s, flowers, clock)

	// no seeds yet
	if _, err := svc.Execute(ctx, 1, 1); !errors.Is(err, domain.ErrInsufficientSeeds) {
		t.Fatalf("want ErrInsufficientSeeds, got %v", err)
	}
	_ = s.Upsert(ctx, 1, 1, 3)

	planted, err := svc.Execute(ctx, 1, 1)
	if err != nil {
		t.Fatalf("plant: %v", err)
	}
	if planted.UserID != 1 || s.Quantity(1, 1) != 2 {
		t.Fatalf("unexpected planted=%+v seeds=%d", planted, s.Quantity(1, 1))
	}
	// daily limit
	if _, err := svc.Execute(ctx, 1, 1); !errors.Is(err, domain.ErrPlantLimitReached) {
		t.Fatalf("want ErrPlantLimitReached, got %v", err)
	}
	// template not found
	if _, err := svc.Execute(ctx, 2, 99); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}

	// max active flowers
	uf2 := mock.NewUserFlowerRepo()
	for i := 0; i < 64; i++ {
		_, _ = uf2.Create(ctx, 2, 1, clock.Now().AddDate(0, 0, -2))
	}
	s.Upsert(ctx, 2, 1, 10)
	svc2 := usecases.NewPlantUseCase(mock.NewTxManager(), uf2, s, flowers, clock)
	if _, err := svc2.Execute(ctx, 2, 1); !errors.Is(err, domain.ErrMaxFlowers) {
		t.Fatalf("want ErrMaxFlowers, got %v", err)
	}
}
