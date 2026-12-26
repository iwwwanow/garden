// Package mock provides in-memory implementations of repository interfaces for unit tests.
package mock

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/iwwwanow/garden/apps/server/internal/domain"
)

type UserRepo struct {
	Users  []*domain.User
	nextID int
}

func NewUserRepo() *UserRepo { return &UserRepo{nextID: 1} }

func (r *UserRepo) Create(_ context.Context, username, passwordHash, firstName string, createdAt time.Time) (*domain.User, error) {
	for _, u := range r.Users {
		if u.Username == username {
			return nil, domain.ErrConflict
		}
	}
	u := &domain.User{
		ID: r.nextID, Username: username, PasswordHash: passwordHash,
		FirstName: firstName, CreatedAt: createdAt,
	}
	r.nextID++
	r.Users = append(r.Users, u)
	return copyUser(u), nil
}

func (r *UserRepo) GetByUsername(_ context.Context, username string) (*domain.User, error) {
	for _, u := range r.Users {
		if u.Username == username {
			return copyUser(u), nil
		}
	}
	return nil, domain.ErrNotFound
}

func (r *UserRepo) GetByID(_ context.Context, id int) (*domain.User, error) {
	for _, u := range r.Users {
		if u.ID == id {
			return copyUser(u), nil
		}
	}
	return nil, domain.ErrNotFound
}

func (r *UserRepo) AddFD(_ context.Context, userID, delta int) error {
	for _, u := range r.Users {
		if u.ID == userID {
			u.FDBalance += delta
			return nil
		}
	}
	return domain.ErrNotFound
}

func (r *UserRepo) UpdateFirstName(_ context.Context, userID int, firstName string) error {
	for _, u := range r.Users {
		if u.ID == userID {
			u.FirstName = firstName
			return nil
		}
	}
	return domain.ErrNotFound
}

func (r *UserRepo) Leaderboard(_ context.Context, limit, offset int) ([]*domain.User, error) {
	sorted := make([]*domain.User, len(r.Users))
	copy(sorted, r.Users)
	for i := 1; i < len(sorted); i++ {
		for j := i; j > 0; j-- {
			if sorted[j].FDBalance > sorted[j-1].FDBalance ||
				(sorted[j].FDBalance == sorted[j-1].FDBalance && sorted[j].ID < sorted[j-1].ID) {
				sorted[j], sorted[j-1] = sorted[j-1], sorted[j]
			}
		}
	}
	if offset >= len(sorted) {
		return make([]*domain.User, 0), nil
	}
	sorted = sorted[offset:]
	if limit < len(sorted) {
		sorted = sorted[:limit]
	}
	result := make([]*domain.User, len(sorted))
	for i, u := range sorted {
		result[i] = copyUser(u)
	}
	return result, nil
}

func (r *UserRepo) ListAll(_ context.Context) ([]*domain.User, error) {
	result := make([]*domain.User, len(r.Users))
	for i, u := range r.Users {
		result[i] = copyUser(u)
	}
	return result, nil
}

func (r *UserRepo) LeaderboardByStreak(_ context.Context, _ time.Time, limit, offset int) ([]*domain.LeaderboardEntry, error) {
	entries := make([]*domain.LeaderboardEntry, 0, len(r.Users))
	for _, u := range r.Users {
		entries = append(entries, &domain.LeaderboardEntry{
			UserID: u.ID, Username: u.Username, FirstName: u.FirstName, Score: 0, FDBalance: u.FDBalance,
		})
	}
	if offset >= len(entries) {
		return make([]*domain.LeaderboardEntry, 0), nil
	}
	entries = entries[offset:]
	if limit < len(entries) {
		entries = entries[:limit]
	}
	return entries, nil
}

func (r *UserRepo) LeaderboardBySeeds(_ context.Context, limit, offset int) ([]*domain.LeaderboardEntry, error) {
	entries := make([]*domain.LeaderboardEntry, 0, len(r.Users))
	for _, u := range r.Users {
		entries = append(entries, &domain.LeaderboardEntry{
			UserID: u.ID, Username: u.Username, FirstName: u.FirstName, Score: 0, FDBalance: u.FDBalance,
		})
	}
	if offset >= len(entries) {
		return make([]*domain.LeaderboardEntry, 0), nil
	}
	entries = entries[offset:]
	if limit < len(entries) {
		entries = entries[:limit]
	}
	return entries, nil
}

func (r *UserRepo) ByID(id int) *domain.User {
	for _, u := range r.Users {
		if u.ID == id {
			return u
		}
	}
	return nil
}

func copyUser(u *domain.User) *domain.User { c := *u; return &c }

type FlowerRepo struct {
	Flowers []*domain.Flower
}

func NewFlowerRepo(flowers ...*domain.Flower) *FlowerRepo { return &FlowerRepo{Flowers: flowers} }

func (r *FlowerRepo) GetByID(_ context.Context, id int) (*domain.Flower, error) {
	for _, f := range r.Flowers {
		if f.ID == id {
			return f, nil
		}
	}
	return nil, domain.ErrNotFound
}

func (r *FlowerRepo) ListAll(_ context.Context) ([]*domain.Flower, error) {
	if r.Flowers == nil {
		return make([]*domain.Flower, 0), nil
	}
	return r.Flowers, nil
}

type UserFlowerRepo struct {
	Flowers []*domain.UserFlower
	nextID  int
}

func NewUserFlowerRepo() *UserFlowerRepo { return &UserFlowerRepo{nextID: 1} }

func (r *UserFlowerRepo) Create(_ context.Context, userID, flowerID int, createdAt time.Time) (*domain.UserFlower, error) {
	uf := &domain.UserFlower{
		ID: r.nextID, UserID: userID, FlowerID: flowerID, Day: 1, CreatedAt: createdAt,
	}
	r.nextID++
	r.Flowers = append(r.Flowers, uf)
	return uf, nil
}

func (r *UserFlowerRepo) GetByID(_ context.Context, id int) (*domain.UserFlower, error) {
	for _, uf := range r.Flowers {
		if uf.ID == id {
			c := *uf
			return &c, nil
		}
	}
	return nil, domain.ErrNotFound
}

func (r *UserFlowerRepo) ListByUserID(_ context.Context, userID int) ([]*domain.UserFlower, error) {
	result := make([]*domain.UserFlower, 0)
	for _, uf := range r.Flowers {
		if uf.UserID == userID {
			c := *uf
			result = append(result, &c)
		}
	}
	return result, nil
}

func (r *UserFlowerRepo) CountActiveByUserID(_ context.Context, userID int) (int, error) {
	count := 0
	for _, uf := range r.Flowers {
		if uf.UserID == userID && !uf.IsDried {
			count++
		}
	}
	return count, nil
}

func (r *UserFlowerRepo) CountPlantedToday(_ context.Context, userID int, date time.Time) (int, error) {
	start := date.UTC().Truncate(24 * time.Hour)
	end := start.AddDate(0, 0, 1)
	count := 0
	for _, uf := range r.Flowers {
		if uf.UserID == userID && !uf.CreatedAt.Before(start) && uf.CreatedAt.Before(end) {
			count++
		}
	}
	return count, nil
}

func (r *UserFlowerRepo) ListActiveOnDate(_ context.Context, date time.Time) ([]*domain.UserFlower, error) {
	upper := date.UTC().Truncate(24*time.Hour).AddDate(0, 0, 1)
	result := make([]*domain.UserFlower, 0)
	for _, uf := range r.Flowers {
		if !uf.IsDried && uf.CreatedAt.Before(upper) {
			c := *uf
			result = append(result, &c)
		}
	}
	return result, nil
}

func (r *UserFlowerRepo) IncrementDay(_ context.Context, id int) error {
	for _, uf := range r.Flowers {
		if uf.ID == id {
			uf.Day++
			return nil
		}
	}
	return domain.ErrNotFound
}

func (r *UserFlowerRepo) SetDried(_ context.Context, id int, driedAt time.Time) error {
	for _, uf := range r.Flowers {
		if uf.ID == id {
			uf.IsDried = true
			d := driedAt.UTC().Truncate(24 * time.Hour)
			uf.DriedAt = &d
			return nil
		}
	}
	return domain.ErrNotFound
}

func (r *UserFlowerRepo) SetHidden(_ context.Context, id int, hidden bool) error {
	for _, uf := range r.Flowers {
		if uf.ID == id {
			uf.IsHidden = hidden
			return nil
		}
	}
	return domain.ErrNotFound
}

func (r *UserFlowerRepo) SetLastWatered(_ context.Context, id int, date time.Time) error {
	d := date.UTC().Truncate(24 * time.Hour)
	for _, uf := range r.Flowers {
		if uf.ID == id {
			uf.LastWateredAt = &d
			return nil
		}
	}
	return domain.ErrNotFound
}

func (r *UserFlowerRepo) SetLastWateredForActive(_ context.Context, date time.Time) error {
	d := date.UTC().Truncate(24 * time.Hour)
	for _, uf := range r.Flowers {
		if !uf.IsDried {
			uf.LastWateredAt = &d
		}
	}
	return nil
}

func (r *UserFlowerRepo) ByID(id int) *domain.UserFlower {
	for _, uf := range r.Flowers {
		if uf.ID == id {
			return uf
		}
	}
	return nil
}

type WateringRepo struct {
	Records []WateringRecord
}

type WateringRecord struct {
	UserFlowerID    int
	WateredByUserID int
	Date            time.Time
}

func NewWateringRepo() *WateringRepo { return &WateringRepo{} }

func (r *WateringRepo) Record(_ context.Context, userFlowerID, wateredByUserID int, date time.Time) error {
	d := date.UTC().Truncate(24 * time.Hour)
	for _, w := range r.Records {
		if w.UserFlowerID == userFlowerID && w.Date.Equal(d) {
			return domain.ErrConflict
		}
	}
	r.Records = append(r.Records, WateringRecord{userFlowerID, wateredByUserID, d})
	return nil
}

func (r *WateringRepo) AnyOnDate(_ context.Context, userFlowerID int, date time.Time) (bool, error) {
	d := date.UTC().Truncate(24 * time.Hour)
	for _, w := range r.Records {
		if w.UserFlowerID == userFlowerID && w.Date.Equal(d) {
			return true, nil
		}
	}
	return false, nil
}

func (r *WateringRepo) WateredIDsOnDate(_ context.Context, date time.Time) (map[int]bool, error) {
	d := date.UTC().Truncate(24 * time.Hour)
	ids := make(map[int]bool)
	for _, w := range r.Records {
		if w.Date.Equal(d) {
			ids[w.UserFlowerID] = true
		}
	}
	return ids, nil
}

func (r *WateringRepo) DeleteOnDate(_ context.Context, date time.Time) error {
	d := date.UTC().Truncate(24 * time.Hour)
	kept := r.Records[:0]
	for _, w := range r.Records {
		if !w.Date.Equal(d) {
			kept = append(kept, w)
		}
	}
	r.Records = kept
	return nil
}

type SeedRepo struct {
	Seeds  map[string]*domain.Seed
	nextID int
}

func NewSeedRepo() *SeedRepo { return &SeedRepo{Seeds: make(map[string]*domain.Seed), nextID: 1} }

func seedKey(userID, flowerID int) string { return fmt.Sprintf("%d:%d", userID, flowerID) }

func (r *SeedRepo) ListByUserID(_ context.Context, userID int) ([]*domain.Seed, error) {
	result := make([]*domain.Seed, 0)
	for _, s := range r.Seeds {
		if s.UserID == userID {
			c := *s
			result = append(result, &c)
		}
	}
	return result, nil
}

func (r *SeedRepo) GetByUserAndFlower(_ context.Context, userID, flowerID int) (*domain.Seed, error) {
	if s, ok := r.Seeds[seedKey(userID, flowerID)]; ok {
		c := *s
		return &c, nil
	}
	return nil, domain.ErrNotFound
}

func (r *SeedRepo) Upsert(_ context.Context, userID, flowerID, delta int) error {
	k := seedKey(userID, flowerID)
	if s, ok := r.Seeds[k]; ok {
		s.Quantity += delta
	} else {
		r.Seeds[k] = &domain.Seed{ID: r.nextID, UserID: userID, FlowerID: flowerID, Quantity: delta}
		r.nextID++
	}
	return nil
}

func (r *SeedRepo) Quantity(userID, flowerID int) int {
	if s, ok := r.Seeds[seedKey(userID, flowerID)]; ok {
		return s.Quantity
	}
	return 0
}

type NotificationRepo struct {
	Notifications []*domain.Notification
	nextID        int
}

func NewNotificationRepo() *NotificationRepo { return &NotificationRepo{nextID: 1} }

func (r *NotificationRepo) MarkAllRead(_ context.Context, userID int) error {
	for _, n := range r.Notifications {
		if n.UserID == userID {
			n.IsRead = true
		}
	}
	return nil
}

func (r *NotificationRepo) Create(_ context.Context, userID int, notifType string, payload map[string]any, createdAt time.Time) error {
	data, _ := json.Marshal(payload)
	r.Notifications = append(r.Notifications, &domain.Notification{
		ID: r.nextID, UserID: userID, Type: notifType, Payload: data, CreatedAt: createdAt,
	})
	r.nextID++
	return nil
}

func (r *NotificationRepo) ListByUserID(_ context.Context, userID int) ([]*domain.Notification, error) {
	result := make([]*domain.Notification, 0)
	for _, n := range r.Notifications {
		if n.UserID == userID {
			c := *n
			result = append(result, &c)
		}
	}
	return result, nil
}

func (r *NotificationRepo) OfType(userID int, notifType string) *domain.Notification {
	for _, n := range r.Notifications {
		if n.UserID == userID && n.Type == notifType {
			return n
		}
	}
	return nil
}

type TickRepo struct {
	Dates map[string]time.Time
}

func NewTickRepo() *TickRepo { return &TickRepo{Dates: make(map[string]time.Time)} }

func (r *TickRepo) LastProcessedDate(_ context.Context) (*time.Time, error) {
	var latest *time.Time
	for _, d := range r.Dates {
		if latest == nil || d.After(*latest) {
			c := d
			latest = &c
		}
	}
	return latest, nil
}

func (r *TickRepo) MarkProcessed(_ context.Context, date time.Time) error {
	d := date.UTC().Truncate(24 * time.Hour)
	r.Dates[d.Format("2006-01-02")] = d
	return nil
}

type TxManager struct{}

func NewTxManager() *TxManager { return &TxManager{} }

func (TxManager) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	return fn(ctx)
}

type MaintenanceRepo struct {
	Users         *UserRepo
	Flowers       *UserFlowerRepo
	Waterings     *WateringRepo
	Seeds         *SeedRepo
	Notifications *NotificationRepo
	Ticks         *TickRepo
}

func (r *MaintenanceRepo) ResetUserData(_ context.Context) error {
	if r.Users != nil {
		r.Users.Users = nil
		r.Users.nextID = 1
	}
	if r.Flowers != nil {
		r.Flowers.Flowers = nil
		r.Flowers.nextID = 1
	}
	if r.Waterings != nil {
		r.Waterings.Records = nil
	}
	if r.Seeds != nil {
		r.Seeds.Seeds = make(map[string]*domain.Seed)
		r.Seeds.nextID = 1
	}
	if r.Notifications != nil {
		r.Notifications.Notifications = nil
		r.Notifications.nextID = 1
	}
	if r.Ticks != nil {
		r.Ticks.Dates = make(map[string]time.Time)
	}
	return nil
}

func (r *MaintenanceRepo) ResetUserGarden(_ context.Context, userID int) error {
	if r.Flowers != nil {
		removed := make(map[int]bool)
		kept := make([]*domain.UserFlower, 0, len(r.Flowers.Flowers))
		for _, uf := range r.Flowers.Flowers {
			if uf.UserID == userID {
				removed[uf.ID] = true
				continue
			}
			kept = append(kept, uf)
		}
		r.Flowers.Flowers = kept
		if r.Waterings != nil {
			keptW := r.Waterings.Records[:0]
			for _, w := range r.Waterings.Records {
				if !removed[w.UserFlowerID] {
					keptW = append(keptW, w)
				}
			}
			r.Waterings.Records = keptW
		}
	}
	if r.Seeds != nil {
		for k, s := range r.Seeds.Seeds {
			if s.UserID == userID {
				delete(r.Seeds.Seeds, k)
			}
		}
	}
	if r.Notifications != nil {
		kept := make([]*domain.Notification, 0, len(r.Notifications.Notifications))
		for _, n := range r.Notifications.Notifications {
			if n.UserID == userID {
				continue
			}
			kept = append(kept, n)
		}
		r.Notifications.Notifications = kept
	}
	return nil
}

type WateringRequestRepo struct {
	Requests map[string]bool
}

func NewWateringRequestRepo() *WateringRequestRepo {
	return &WateringRequestRepo{Requests: make(map[string]bool)}
}

func (r *WateringRequestRepo) Create(_ context.Context, userFlowerID, requestedByUserID int, date, _ time.Time) error {
	key := fmt.Sprintf("%d:%d:%s", userFlowerID, requestedByUserID, date.UTC().Format("2006-01-02"))
	if r.Requests[key] {
		return domain.ErrConflict
	}
	r.Requests[key] = true
	return nil
}
