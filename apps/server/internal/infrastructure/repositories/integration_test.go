package repositories_test

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/iwwwanow/garden/apps/server/internal/domain"
	"github.com/iwwwanow/garden/apps/server/internal/infrastructure/db"
	sqlrepos "github.com/iwwwanow/garden/apps/server/internal/infrastructure/repositories"
)

func setupDB(t *testing.T) *sql.DB {
	t.Helper()
	path := filepath.Join(t.TempDir(), "garden.db")
	sqlDB, err := db.OpenAndMigrate(context.Background(), path)
	if err != nil {
		t.Fatalf("open and migrate: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	return sqlDB
}

func TestMigrations_SeedFlowersAndIdempotent(t *testing.T) {
	sqlDB := setupDB(t)
	if err := db.Migrate(sqlDB); err != nil {
		t.Fatalf("second migrate: %v", err)
	}
	flowers := sqlrepos.NewFlowerRepository(sqlDB)
	list, err := flowers.ListAll(context.Background())
	if err != nil {
		t.Fatalf("list flowers: %v", err)
	}
	if len(list) != 3 {
		t.Fatalf("expected 3 seeded flowers, got %d", len(list))
	}
}

func TestUserRepo_CreateGetLeaderboard(t *testing.T) {
	sqlDB := setupDB(t)
	ctx := context.Background()
	users := sqlrepos.NewUserRepository(sqlDB)
	now := time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC)

	alice, err := users.Create(ctx, "alice", "hash", "Alice", now)
	if err != nil {
		t.Fatalf("create alice: %v", err)
	}
	bob, err := users.Create(ctx, "bob", "hash", "Bob", now)
	if err != nil {
		t.Fatalf("create bob: %v", err)
	}
	if _, err := users.Create(ctx, "alice", "hash", "Alice", now); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("duplicate username: want ErrConflict, got %v", err)
	}
	if err := users.AddFD(ctx, alice.ID, 100); err != nil {
		t.Fatalf("add fd: %v", err)
	}
	if err := users.AddFD(ctx, bob.ID, 50); err != nil {
		t.Fatalf("add fd: %v", err)
	}
	lb, err := users.Leaderboard(ctx, 10, 0)
	if err != nil {
		t.Fatalf("leaderboard: %v", err)
	}
	if len(lb) != 2 || lb[0].Username != "alice" {
		t.Fatalf("unexpected leaderboard: %+v", lb)
	}
	if _, err := users.GetByUsername(ctx, "missing"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}

func TestWateringRepo_UniquePerFlowerPerDay(t *testing.T) {
	sqlDB := setupDB(t)
	ctx := context.Background()
	users := sqlrepos.NewUserRepository(sqlDB)
	userFlowers := sqlrepos.NewUserFlowerRepository(sqlDB)
	waterings := sqlrepos.NewWateringRepository(sqlDB)
	now := time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC)
	day := time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC)

	u1, _ := users.Create(ctx, "u1", "h", "U1", now)
	u2, _ := users.Create(ctx, "u2", "h", "U2", now)
	uf, err := userFlowers.Create(ctx, u1.ID, 1, now)
	if err != nil {
		t.Fatalf("create user flower: %v", err)
	}
	if err := waterings.Record(ctx, uf.ID, u2.ID, day); err != nil {
		t.Fatalf("record first watering: %v", err)
	}
	if err := waterings.Record(ctx, uf.ID, u1.ID, day); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("second watering same day by another user: want ErrConflict, got %v", err)
	}
	if err := userFlowers.SetLastWatered(ctx, uf.ID, day); err != nil {
		t.Fatalf("set last watered: %v", err)
	}
	got, err := userFlowers.GetByID(ctx, uf.ID)
	if err != nil {
		t.Fatalf("get user flower: %v", err)
	}
	if got.LastWateredAt == nil || got.LastWateredAt.UTC().Format("2006-01-02") != "2026-12-21" {
		t.Fatalf("last watered: %v", got.LastWateredAt)
	}
	if err := waterings.DeleteOnDate(ctx, day); err != nil {
		t.Fatalf("delete waterings: %v", err)
	}
	any, err := waterings.AnyOnDate(ctx, uf.ID, day)
	if err != nil || any {
		t.Fatalf("expected watering removed, any=%v err=%v", any, err)
	}
}

func TestFullFlowAndMaintenance(t *testing.T) {
	sqlDB := setupDB(t)
	ctx := context.Background()
	users := sqlrepos.NewUserRepository(sqlDB)
	userFlowers := sqlrepos.NewUserFlowerRepository(sqlDB)
	seeds := sqlrepos.NewSeedRepository(sqlDB)
	notifications := sqlrepos.NewNotificationRepository(sqlDB)
	ticks := sqlrepos.NewTickRepository(sqlDB)
	maintenance := sqlrepos.NewMaintenanceRepository(sqlDB)
	tx := sqlrepos.NewTransactor(sqlDB)
	now := time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC)

	user, err := users.Create(ctx, "testuser", "hash", "Test", now)
	if err != nil {
		t.Fatalf("create user: %v", err)
	}
	if err := seeds.Upsert(ctx, user.ID, 1, 3); err != nil {
		t.Fatalf("upsert seeds: %v", err)
	}
	uf, err := userFlowers.Create(ctx, user.ID, 1, now)
	if err != nil {
		t.Fatalf("create user flower: %v", err)
	}
	count, err := userFlowers.CountPlantedToday(ctx, user.ID, now)
	if err != nil || count != 1 {
		t.Fatalf("count planted today: count=%d err=%v", count, err)
	}
	if err := notifications.Create(ctx, user.ID, "test_event", map[string]any{"foo": "bar"}, now); err != nil {
		t.Fatalf("create notification: %v", err)
	}
	list, err := notifications.ListByUserID(ctx, user.ID)
	if err != nil || len(list) != 1 {
		t.Fatalf("list notifications: len=%d err=%v", len(list), err)
	}

	if err := ticks.MarkProcessed(ctx, now); err != nil {
		t.Fatalf("mark tick: %v", err)
	}
	last, err := ticks.LastProcessedDate(ctx)
	if err != nil || last == nil || last.Format("2006-01-02") != "2026-12-21" {
		t.Fatalf("last tick: %v err=%v", last, err)
	}

	if err := tx.WithinTx(ctx, func(txCtx context.Context) error {
		return maintenance.ResetUserData(txCtx)
	}); err != nil {
		t.Fatalf("reset: %v", err)
	}
	if _, err := users.GetByID(ctx, user.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("expected user removed, got %v", err)
	}
	if _, err := userFlowers.GetByID(ctx, uf.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("expected flower removed, got %v", err)
	}
	last, err = ticks.LastProcessedDate(ctx)
	if err != nil || last != nil {
		t.Fatalf("expected tick state cleared, got %v err=%v", last, err)
	}
}
