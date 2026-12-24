package usecases_test

import (
	"context"
	"testing"

	"github.com/iwwwanow/garden/apps/server/internal/application/repositories/mock"
	"github.com/iwwwanow/garden/apps/server/internal/application/use-cases"
)

type tickFixture struct {
	uf     *mock.UserFlowerRepo
	w      *mock.WateringRepo
	users  *mock.UserRepo
	seeds  *mock.SeedRepo
	n      *mock.NotificationRepo
	ticks  *mock.TickRepo
	tick   *usecases.RunTickUseCase
	clock  *fixedClock
	logger *fakeLogger
}

func newTickFixture(t interface{ Helper() }, now func() *fixedClock) *tickFixture {
	f := &tickFixture{
		uf: mock.NewUserFlowerRepo(), w: mock.NewWateringRepo(), users: mock.NewUserRepo(),
		seeds: mock.NewSeedRepo(), n: mock.NewNotificationRepo(), ticks: mock.NewTickRepo(),
		logger: &fakeLogger{},
	}
	f.clock = now()
	f.tick = usecases.NewRunTickUseCase(
		mock.NewTxManager(), f.ticks, f.uf, f.w, f.users, f.seeds, f.n, f.clock, f.logger,
	)
	return f
}

func TestTick_FlowerDriesWhenNotWatered(t *testing.T) {
	ctx := context.Background()
	clock := fixedClockAt(2026, 12, 21)
	f := newTickFixture(t, func() *fixedClock { return clock })
	_, _ = f.users.Create(ctx, "alice", "hash", "Alice", clock.Now().AddDate(0, 0, -1))
	_, _ = f.uf.Create(ctx, 1, 1, clock.Now().AddDate(0, 0, -1))

	if err := f.tick.Execute(ctx, clock.Today()); err != nil {
		t.Fatalf("tick error: %v", err)
	}
	flower := f.uf.ByID(1)
	if !flower.IsDried {
		t.Fatal("expected flower to be dried")
	}
	if f.n.OfType(1, "flower_dried") == nil {
		t.Fatal("expected flower_dried notification")
	}
}

func TestTick_IdempotentByDate(t *testing.T) {
	ctx := context.Background()
	clock := fixedClockAt(2026, 12, 21)
	f := newTickFixture(t, func() *fixedClock { return clock })
	_, _ = f.users.Create(ctx, "alice", "hash", "Alice", clock.Now().AddDate(0, 0, -1))
	_, _ = f.uf.Create(ctx, 1, 1, clock.Now().AddDate(0, 0, -1))
	_ = f.w.Record(ctx, 1, 1, clock.Today())

	for i := 0; i < 2; i++ {
		if err := f.tick.Execute(ctx, clock.Today()); err != nil {
			t.Fatalf("tick %d error: %v", i, err)
		}
	}
	flower := f.uf.ByID(1)
	if flower.Day != 2 {
		t.Fatalf("day: got %d, want 2", flower.Day)
	}
	if f.users.ByID(1).FDBalance != 1 {
		t.Fatalf("fd_balance: got %d, want 1", f.users.ByID(1).FDBalance)
	}
	if len(f.n.Notifications) != 0 {
		t.Fatalf("unexpected duplicate notifications: %d", len(f.n.Notifications))
	}
}

func TestTick_SeedGivenOnDay7(t *testing.T) {
	ctx := context.Background()
	clock := fixedClockAt(2026, 12, 21)
	f := newTickFixture(t, func() *fixedClock { return clock })
	_, _ = f.users.Create(ctx, "alice", "hash", "Alice", clock.Now().AddDate(0, 0, -1))
	flower, _ := f.uf.Create(ctx, 1, 1, clock.Now().AddDate(0, 0, -1))
	for i := 0; i < 5; i++ {
		_ = f.uf.IncrementDay(ctx, flower.ID)
	}
	_ = f.w.Record(ctx, flower.ID, 1, clock.Today())

	if err := f.tick.Execute(ctx, clock.Today()); err != nil {
		t.Fatalf("tick error: %v", err)
	}
	if f.seeds.Quantity(1, 1) != 1 {
		t.Fatalf("expected 1 seed, got %d", f.seeds.Quantity(1, 1))
	}
	if f.n.OfType(1, "seed_earned") == nil {
		t.Fatal("expected seed_earned notification")
	}
}

func TestTick_CatchesUpMissedDays(t *testing.T) {
	ctx := context.Background()
	clock := fixedClockAt(2026, 12, 21)
	f := newTickFixture(t, func() *fixedClock { return clock })
	day0 := clock.Today().AddDate(0, 0, -2)
	day1 := clock.Today().AddDate(0, 0, -1)
	day2 := clock.Today()
	_, _ = f.users.Create(ctx, "alice", "hash", "Alice", day0)
	_, _ = f.uf.Create(ctx, 1, 1, day0)

	// day0 watered and processed; then day1 watered; day2 missed entirely.
	_ = f.w.Record(ctx, 1, 1, day0)
	if err := f.tick.Execute(ctx, day0); err != nil {
		t.Fatalf("tick day0: %v", err)
	}
	_ = f.w.Record(ctx, 1, 1, day1)
	if err := f.tick.Execute(ctx, day2); err != nil {
		t.Fatalf("tick catch-up: %v", err)
	}

	flower := f.uf.ByID(1)
	if flower.Day != 3 {
		t.Fatalf("day: got %d, want 3 after day0 and day1", flower.Day)
	}
	if !flower.IsDried {
		t.Fatal("expected flower to dry on missed day2")
	}
	if f.users.ByID(1).FDBalance != 3 { // day1=1 + day2=2
		t.Fatalf("fd_balance: got %d, want 3", f.users.ByID(1).FDBalance)
	}
	processed := len(f.ticks.Dates)
	if processed != 3 {
		t.Fatalf("processed dates: got %d, want 3", processed)
	}
}

func TestDevTick_RewindsTodaysWatering(t *testing.T) {
	ctx := context.Background()
	clock := fixedClockAt(2026, 12, 21)
	f := newTickFixture(t, func() *fixedClock { return clock })
	_, _ = f.users.Create(ctx, "alice", "hash", "Alice", clock.Now().AddDate(0, 0, -1))
	flower, _ := f.uf.Create(ctx, 1, 1, clock.Now().AddDate(0, 0, -1))
	_ = f.w.Record(ctx, flower.ID, 1, clock.Today())

	devTick := usecases.NewDevTickUseCase(f.tick, mock.NewTxManager(), f.w, f.uf, clock)
	if err := devTick.Execute(ctx); err != nil {
		t.Fatalf("dev tick: %v", err)
	}
	if f.uf.ByID(1).Day != 2 {
		t.Fatalf("day: got %d, want 2", f.uf.ByID(1).Day)
	}
	watered, _ := f.w.AnyOnDate(ctx, flower.ID, clock.Today())
	if watered {
		t.Fatal("today's watering should be removed after dev tick")
	}
	lw := f.uf.ByID(1).LastWateredAt
	if lw == nil || !lw.Equal(clock.Today().AddDate(0, 0, -1)) {
		t.Fatalf("last watered: got %v, want yesterday", lw)
	}
}

func TestTick_SkipsAlreadyDried(t *testing.T) {
	ctx := context.Background()
	clock := fixedClockAt(2026, 12, 21)
	f := newTickFixture(t, func() *fixedClock { return clock })
	_, _ = f.users.Create(ctx, "alice", "hash", "Alice", clock.Now().AddDate(0, 0, -1))
	_, _ = f.uf.Create(ctx, 1, 1, clock.Now().AddDate(0, 0, -1))
	_ = f.uf.SetDried(ctx, 1, clock.Today())

	if err := f.tick.Execute(ctx, clock.Today()); err != nil {
		t.Fatalf("tick error: %v", err)
	}
	if f.users.ByID(1).FDBalance != 0 {
		t.Fatal("dried flower should not contribute FD")
	}
}
