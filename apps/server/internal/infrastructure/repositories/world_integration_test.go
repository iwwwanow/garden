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

func setupWorldDB(t *testing.T) *sql.DB {
	t.Helper()
	path := filepath.Join(t.TempDir(), "world.db")
	sqlDB, err := db.OpenWorldAndMigrate(context.Background(), path)
	if err != nil {
		t.Fatalf("open world: %v", err)
	}
	if err := db.MigrateWorld(sqlDB); err != nil {
		t.Fatalf("second world migrate: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	return sqlDB
}

func TestWorldMigrationsAndRepository(t *testing.T) {
	sqlDB := setupWorldDB(t)
	ctx := context.Background()
	repo := sqlrepos.NewWorldRepository(sqlDB)
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)

	list, err := repo.ListFlowers(ctx)
	if err != nil || len(list) != 0 {
		t.Fatalf("initial list: %v len=%d", err, len(list))
	}
	if _, ok, err := repo.GetMeta(ctx, domain.WorldMetaInitialized); err != nil || ok {
		t.Fatalf("initial meta: ok=%v err=%v", ok, err)
	}
	if rev, err := repo.Revision(ctx); err != nil || rev != 0 {
		t.Fatalf("initial revision: rev=%d err=%v", rev, err)
	}

	if err := repo.UpsertFlower(ctx, &domain.WorldFlower{
		UserFlowerID: 10, PositionX: -3, PositionZ: -2, CreatedAt: now,
	}); err != nil {
		t.Fatalf("upsert: %v", err)
	}
	if err := repo.UpsertFlower(ctx, &domain.WorldFlower{
		UserFlowerID: 10, PositionX: 1.5, PositionZ: 2.5, CreatedAt: now,
	}); err != nil {
		t.Fatalf("upsert update: %v", err)
	}
	list, err = repo.ListFlowers(ctx)
	if err != nil || len(list) != 1 || list[0].PositionX != 1.5 || list[0].PositionZ != 2.5 {
		t.Fatalf("list after upsert: %+v err=%v", list, err)
	}

	if err := repo.SetMeta(ctx, domain.WorldMetaInitialized, "1"); err != nil {
		t.Fatalf("set meta: %v", err)
	}
	if val, ok, err := repo.GetMeta(ctx, domain.WorldMetaInitialized); err != nil || !ok || val != "1" {
		t.Fatalf("get meta: val=%q ok=%v err=%v", val, ok, err)
	}
	if rev, err := repo.IncrementRevision(ctx); err != nil || rev != 1 {
		t.Fatalf("increment revision: rev=%d err=%v", rev, err)
	}
	if rev, err := repo.IncrementRevision(ctx); err != nil || rev != 2 {
		t.Fatalf("increment revision 2: rev=%d err=%v", rev, err)
	}

	if err := repo.DeleteFlower(ctx, 10); err != nil {
		t.Fatalf("delete flower: %v", err)
	}
	list, err = repo.ListFlowers(ctx)
	if err != nil || len(list) != 0 {
		t.Fatalf("list after delete: %+v err=%v", list, err)
	}
	if err := repo.UpsertFlower(ctx, &domain.WorldFlower{UserFlowerID: 11, PositionX: 0, PositionZ: 0, CreatedAt: now}); err != nil {
		t.Fatalf("upsert for delete all: %v", err)
	}
	if err := repo.DeleteAllFlowers(ctx); err != nil {
		t.Fatalf("delete all: %v", err)
	}
	list, err = repo.ListFlowers(ctx)
	if err != nil || len(list) != 0 {
		t.Fatalf("list after delete all: %+v err=%v", list, err)
	}

	rollbackErr := errors.New("rollback")
	err = repo.WithinTx(ctx, func(txCtx context.Context) error {
		if err := repo.UpsertFlower(txCtx, &domain.WorldFlower{UserFlowerID: 12, PositionX: 2, PositionZ: 2, CreatedAt: now}); err != nil {
			return err
		}
		return rollbackErr
	})
	if !errors.Is(err, rollbackErr) {
		t.Fatalf("rollback tx: %v", err)
	}
	list, err = repo.ListFlowers(ctx)
	if err != nil || len(list) != 0 {
		t.Fatalf("rolled back insert leaked: %+v err=%v", list, err)
	}
}

func TestResetUserGardenPreservesOthersAndAccount(t *testing.T) {
	sqlDB := setupDB(t)
	ctx := context.Background()
	users := sqlrepos.NewUserRepository(sqlDB)
	userFlowers := sqlrepos.NewUserFlowerRepository(sqlDB)
	waterings := sqlrepos.NewWateringRepository(sqlDB)
	waterRequests := sqlrepos.NewWateringRequestRepository(sqlDB)
	seeds := sqlrepos.NewSeedRepository(sqlDB)
	notifications := sqlrepos.NewNotificationRepository(sqlDB)
	ticks := sqlrepos.NewTickRepository(sqlDB)
	maintenance := sqlrepos.NewMaintenanceRepository(sqlDB)
	tx := sqlrepos.NewTransactor(sqlDB)
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)
	today := time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC)

	owner, err := users.Create(ctx, "test-user", "hash", "Test User", now)
	if err != nil {
		t.Fatalf("create owner: %v", err)
	}
	alice, err := users.Create(ctx, "alice", "hash", "Alice", now)
	if err != nil {
		t.Fatalf("create alice: %v", err)
	}
	ownerFlower, _ := userFlowers.Create(ctx, owner.ID, 1, now)
	aliceFlower, _ := userFlowers.Create(ctx, alice.ID, 1, now)

	if err := waterings.Record(ctx, ownerFlower.ID, alice.ID, today); err != nil {
		t.Fatalf("record owner watering: %v", err)
	}
	if err := waterings.Record(ctx, aliceFlower.ID, alice.ID, today); err != nil {
		t.Fatalf("record alice watering: %v", err)
	}
	if err := waterRequests.Create(ctx, ownerFlower.ID, alice.ID, today, now); err != nil {
		t.Fatalf("request owner watering: %v", err)
	}
	if err := seeds.Upsert(ctx, owner.ID, 1, 2); err != nil {
		t.Fatalf("owner seeds: %v", err)
	}
	if err := seeds.Upsert(ctx, alice.ID, 1, 3); err != nil {
		t.Fatalf("alice seeds: %v", err)
	}
	if err := notifications.Create(ctx, owner.ID, "flower_watered", map[string]any{"a": 1}, now); err != nil {
		t.Fatalf("owner notification: %v", err)
	}
	if err := notifications.Create(ctx, alice.ID, "seeds_received", map[string]any{"b": 2}, now); err != nil {
		t.Fatalf("alice notification: %v", err)
	}
	if err := ticks.MarkProcessed(ctx, today); err != nil {
		t.Fatalf("mark tick: %v", err)
	}

	if err := tx.WithinTx(ctx, func(txCtx context.Context) error {
		return maintenance.ResetUserGarden(txCtx, owner.ID)
	}); err != nil {
		t.Fatalf("reset user garden: %v", err)
	}

	if _, err := users.GetByID(ctx, owner.ID); err != nil {
		t.Fatalf("owner account must survive: %v", err)
	}
	if _, err := userFlowers.GetByID(ctx, ownerFlower.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("owner flower must be removed: %v", err)
	}
	if _, err := waterings.AnyOnDate(ctx, ownerFlower.ID, today); err != nil {
		t.Fatalf("check owner watering: %v", err)
	}
	var requestCount int
	if err := sqlDB.QueryRowContext(ctx, `SELECT COUNT(*) FROM watering_requests WHERE user_flower_id = ?`, ownerFlower.ID).Scan(&requestCount); err != nil {
		t.Fatalf("count watering_requests: %v", err)
	}
	if requestCount != 0 {
		t.Fatalf("owner watering_requests must be removed, got %d", requestCount)
	}
	ownerNotifs, _ := notifications.ListByUserID(ctx, owner.ID)
	if len(ownerNotifs) != 0 {
		t.Fatalf("owner notifications must be cleared, got %d", len(ownerNotifs))
	}
	ownerSeeds, _ := seeds.ListByUserID(ctx, owner.ID)
	if len(ownerSeeds) != 0 {
		t.Fatalf("owner seeds must be cleared, got %d", len(ownerSeeds))
	}

	if _, err := userFlowers.GetByID(ctx, aliceFlower.ID); err != nil {
		t.Fatalf("alice flower must survive: %v", err)
	}
	aliceWatered, err := waterings.AnyOnDate(ctx, aliceFlower.ID, today)
	if err != nil || !aliceWatered {
		t.Fatalf("alice watering must survive: %v err=%v", aliceWatered, err)
	}
	aliceSeeds, _ := seeds.ListByUserID(ctx, alice.ID)
	if len(aliceSeeds) != 1 || aliceSeeds[0].Quantity != 3 {
		t.Fatalf("alice seeds must survive: %+v", aliceSeeds)
	}
	aliceNotifs, _ := notifications.ListByUserID(ctx, alice.ID)
	if len(aliceNotifs) != 1 {
		t.Fatalf("alice notifications must survive: %+v", aliceNotifs)
	}
	last, err := ticks.LastProcessedDate(ctx)
	if err != nil || last == nil {
		t.Fatalf("tick_runs must survive: %v err=%v", last, err)
	}
}
