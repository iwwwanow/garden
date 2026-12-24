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

func TestRepositories_EmptyListsAreArrays(t *testing.T) {
	sqlDB := setupDB(t)
	ctx := context.Background()
	if _, err := sqlDB.ExecContext(ctx, `DELETE FROM flowers`); err != nil {
		t.Fatalf("clear flowers: %v", err)
	}
	now := time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC)

	checkEmpty := func(name string, list any) {
		t.Helper()
		switch v := list.(type) {
		case []*domain.Flower:
			if v == nil || len(v) != 0 {
				t.Fatalf("%s: want non-nil empty slice, got %#v", name, v)
			}
		case []*domain.UserFlower:
			if v == nil || len(v) != 0 {
				t.Fatalf("%s: want non-nil empty slice, got %#v", name, v)
			}
		case []*domain.Seed:
			if v == nil || len(v) != 0 {
				t.Fatalf("%s: want non-nil empty slice, got %#v", name, v)
			}
		case []*domain.Notification:
			if v == nil || len(v) != 0 {
				t.Fatalf("%s: want non-nil empty slice, got %#v", name, v)
			}
		case []*domain.User:
			if v == nil || len(v) != 0 {
				t.Fatalf("%s: want non-nil empty slice, got %#v", name, v)
			}
		case []*domain.LeaderboardEntry:
			if v == nil || len(v) != 0 {
				t.Fatalf("%s: want non-nil empty slice, got %#v", name, v)
			}
		default:
			t.Fatalf("%s: unsupported slice type %T", name, list)
		}
	}

	flowers := sqlrepos.NewFlowerRepository(sqlDB)
	flowerList, err := flowers.ListAll(ctx)
	if err != nil {
		t.Fatalf("list flowers: %v", err)
	}
	checkEmpty("flowers", flowerList)

	userFlowers := sqlrepos.NewUserFlowerRepository(sqlDB)
	userFlowerList, err := userFlowers.ListByUserID(ctx, 1)
	if err != nil {
		t.Fatalf("list user flowers: %v", err)
	}
	checkEmpty("user flowers", userFlowerList)
	activeList, err := userFlowers.ListActiveOnDate(ctx, now)
	if err != nil {
		t.Fatalf("list active user flowers: %v", err)
	}
	checkEmpty("active user flowers", activeList)

	seeds := sqlrepos.NewSeedRepository(sqlDB)
	seedList, err := seeds.ListByUserID(ctx, 1)
	if err != nil {
		t.Fatalf("list seeds: %v", err)
	}
	checkEmpty("seeds", seedList)

	notifications := sqlrepos.NewNotificationRepository(sqlDB)
	notificationList, err := notifications.ListByUserID(ctx, 1)
	if err != nil {
		t.Fatalf("list notifications: %v", err)
	}
	checkEmpty("notifications", notificationList)

	users := sqlrepos.NewUserRepository(sqlDB)
	leaderboard, err := users.Leaderboard(ctx, 10, 0)
	if err != nil {
		t.Fatalf("leaderboard: %v", err)
	}
	checkEmpty("leaderboard", leaderboard)
	streak, err := users.LeaderboardByStreak(ctx, now, 10, 0)
	if err != nil {
		t.Fatalf("leaderboard by streak: %v", err)
	}
	checkEmpty("leaderboard by streak", streak)
	seedLeaderboard, err := users.LeaderboardBySeeds(ctx, 10, 0)
	if err != nil {
		t.Fatalf("leaderboard by seeds: %v", err)
	}
	checkEmpty("leaderboard by seeds", seedLeaderboard)
	userList, err := users.ListAll(ctx)
	if err != nil {
		t.Fatalf("list users: %v", err)
	}
	checkEmpty("users", userList)

	// Offset beyond available entries also yields an empty array, not null.
	if _, err := users.Create(ctx, "alice", "hash", "Alice", now); err != nil {
		t.Fatalf("create user: %v", err)
	}
	streakPage, err := users.LeaderboardByStreak(ctx, now, 10, 100)
	if err != nil {
		t.Fatalf("streak offset: %v", err)
	}
	checkEmpty("streak offset", streakPage)
	seedPage, err := users.LeaderboardBySeeds(ctx, 10, 100)
	if err != nil {
		t.Fatalf("seeds offset: %v", err)
	}
	checkEmpty("seeds offset", seedPage)
	fdPage, err := users.Leaderboard(ctx, 10, 100)
	if err != nil {
		t.Fatalf("fd offset: %v", err)
	}
	checkEmpty("fd offset", fdPage)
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

func TestLeaderboardTabs(t *testing.T) {
	sqlDB := setupDB(t)
	ctx := context.Background()
	users := sqlrepos.NewUserRepository(sqlDB)
	waterings := sqlrepos.NewWateringRepository(sqlDB)
	seeds := sqlrepos.NewSeedRepository(sqlDB)
	userFlowers := sqlrepos.NewUserFlowerRepository(sqlDB)
	now := time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC)

	alice, _ := users.Create(ctx, "alice", "h", "Alice", now)
	bob, _ := users.Create(ctx, "bob", "h", "Bob", now)
	charlie, _ := users.Create(ctx, "charlie", "h", "Charlie", now)
	_ = users.AddFD(ctx, alice.ID, 10)
	_ = users.AddFD(ctx, bob.ID, 20)

	flowerBob, _ := userFlowers.Create(ctx, bob.ID, 1, now.AddDate(0, 0, -5))
	// bob watered on today, yesterday and two days ago -> streak 3
	for i := 0; i < 3; i++ {
		_ = waterings.Record(ctx, flowerBob.ID, bob.ID, now.AddDate(0, 0, -i))
	}
	flowerAlice, _ := userFlowers.Create(ctx, alice.ID, 1, now.AddDate(0, 0, -5))
	// alice watered today only -> streak 1
	_ = waterings.Record(ctx, flowerAlice.ID, alice.ID, now)

	_ = seeds.Upsert(ctx, alice.ID, 1, 5)
	_ = seeds.Upsert(ctx, alice.ID, 2, 2)
	_ = seeds.Upsert(ctx, bob.ID, 1, 3)

	streak, err := users.LeaderboardByStreak(ctx, now, 10, 0)
	if err != nil {
		t.Fatalf("streak: %v", err)
	}
	if len(streak) != 3 || streak[0].UserID != bob.ID || streak[0].Score != 3 || streak[1].Score != 1 || streak[2].Score != 0 {
		t.Fatalf("unexpected streak leaderboard: %+v", streak)
	}
	// charlie has no waterings -> 0
	if streak[2].UserID != charlie.ID {
		t.Fatalf("expected charlie last, got %+v", streak[2])
	}

	seedLB, err := users.LeaderboardBySeeds(ctx, 10, 0)
	if err != nil {
		t.Fatalf("seeds: %v", err)
	}
	if len(seedLB) != 3 || seedLB[0].UserID != alice.ID || seedLB[0].Score != 7 || seedLB[1].Score != 3 || seedLB[2].Score != 0 {
		t.Fatalf("unexpected seeds leaderboard: %+v", seedLB)
	}

	// pagination keeps deterministic order
	page, err := users.LeaderboardBySeeds(ctx, 1, 1)
	if err != nil || len(page) != 1 || page[0].UserID != bob.ID {
		t.Fatalf("seeds page: %+v err=%v", page, err)
	}
}

func TestHerbariumFieldsAndRequestSpam(t *testing.T) {
	sqlDB := setupDB(t)
	ctx := context.Background()
	users := sqlrepos.NewUserRepository(sqlDB)
	userFlowers := sqlrepos.NewUserFlowerRepository(sqlDB)
	requests := sqlrepos.NewWateringRequestRepository(sqlDB)
	now := time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC)

	u, _ := users.Create(ctx, "alice", "h", "Alice", now)
	uf, err := userFlowers.Create(ctx, u.ID, 1, now)
	if err != nil {
		t.Fatalf("create flower: %v", err)
	}
	if err := userFlowers.SetDried(ctx, uf.ID, now); err != nil {
		t.Fatalf("set dried: %v", err)
	}
	if err := userFlowers.SetHidden(ctx, uf.ID, true); err != nil {
		t.Fatalf("set hidden: %v", err)
	}
	got, err := userFlowers.GetByID(ctx, uf.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if !got.IsDried || got.DriedAt == nil || got.DriedAt.Format("2006-01-02") != "2026-12-21" || !got.IsHidden {
		t.Fatalf("unexpected dried/hidden flower: %+v", got)
	}
	if err := requests.Create(ctx, uf.ID, u.ID, now, now); err != nil {
		t.Fatalf("first watering request: %v", err)
	}
	if err := requests.Create(ctx, uf.ID, u.ID, now, now); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("repeat watering request: want ErrConflict, got %v", err)
	}
}
