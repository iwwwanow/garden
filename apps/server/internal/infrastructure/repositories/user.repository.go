package repositories

import (
	"context"
	"database/sql"
	"sort"
	"time"

	"github.com/iwwwanow/garden/apps/server/internal/domain"
)

type UserRepository interface {
	Create(ctx context.Context, username, passwordHash, firstName string, createdAt time.Time) (*domain.User, error)
	GetByUsername(ctx context.Context, username string) (*domain.User, error)
	GetByID(ctx context.Context, id int) (*domain.User, error)
	AddFD(ctx context.Context, userID, delta int) error
	UpdateFirstName(ctx context.Context, userID int, firstName string) error
	Leaderboard(ctx context.Context, limit, offset int) ([]*domain.User, error)
	LeaderboardByStreak(ctx context.Context, today time.Time, limit, offset int) ([]*domain.LeaderboardEntry, error)
	LeaderboardBySeeds(ctx context.Context, limit, offset int) ([]*domain.LeaderboardEntry, error)
	ListAll(ctx context.Context) ([]*domain.User, error)
}

type userRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) UserRepository {
	return &userRepository{db: db}
}

const userColumns = `id, username, password_hash, first_name, telegram_id, fd_balance, created_at`

func scanUser(row interface{ Scan(...any) error }) (*domain.User, error) {
	u := &domain.User{}
	var telegram sql.NullString
	var createdAt string
	err := row.Scan(&u.ID, &u.Username, &u.PasswordHash, &u.FirstName, &telegram, &u.FDBalance, &createdAt)
	if err != nil {
		return nil, mapError(err)
	}
	if telegram.Valid {
		u.TelegramID = &telegram.String
	}
	t, err := parseTime(createdAt)
	if err != nil {
		return nil, err
	}
	u.CreatedAt = t
	return u, nil
}

func (r *userRepository) Create(ctx context.Context, username, passwordHash, firstName string, createdAt time.Time) (*domain.User, error) {
	row := queryer(ctx, r.db).QueryRowContext(ctx,
		`INSERT INTO users (username, password_hash, first_name, created_at) VALUES (?, ?, ?, ?) RETURNING `+userColumns,
		username, passwordHash, firstName, formatTime(createdAt),
	)
	return scanUser(row)
}

func (r *userRepository) GetByUsername(ctx context.Context, username string) (*domain.User, error) {
	row := queryer(ctx, r.db).QueryRowContext(ctx,
		`SELECT `+userColumns+` FROM users WHERE username = ?`, username,
	)
	return scanUser(row)
}

func (r *userRepository) GetByID(ctx context.Context, id int) (*domain.User, error) {
	row := queryer(ctx, r.db).QueryRowContext(ctx,
		`SELECT `+userColumns+` FROM users WHERE id = ?`, id,
	)
	return scanUser(row)
}

func (r *userRepository) AddFD(ctx context.Context, userID, delta int) error {
	_, err := queryer(ctx, r.db).ExecContext(ctx,
		`UPDATE users SET fd_balance = fd_balance + ? WHERE id = ?`, delta, userID,
	)
	return mapError(err)
}

func (r *userRepository) UpdateFirstName(ctx context.Context, userID int, firstName string) error {
	_, err := queryer(ctx, r.db).ExecContext(ctx,
		`UPDATE users SET first_name = ? WHERE id = ?`, firstName, userID,
	)
	return mapError(err)
}

func (r *userRepository) Leaderboard(ctx context.Context, limit, offset int) ([]*domain.User, error) {
	rows, err := queryer(ctx, r.db).QueryContext(ctx,
		`SELECT `+userColumns+` FROM users ORDER BY fd_balance DESC, id ASC LIMIT ? OFFSET ?`, limit, offset,
	)
	if err != nil {
		return nil, mapError(err)
	}
	defer rows.Close()
	users := make([]*domain.User, 0)
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		return nil, mapError(err)
	}
	return users, nil
}

func (r *userRepository) LeaderboardByStreak(ctx context.Context, today time.Time, limit, offset int) ([]*domain.LeaderboardEntry, error) {
	today = today.UTC().Truncate(24 * time.Hour)
	yesterday := today.AddDate(0, 0, -1)

	rows, err := queryer(ctx, r.db).QueryContext(ctx,
		`SELECT DISTINCT watered_by_user_id, watered_date FROM waterings ORDER BY watered_by_user_id, watered_date DESC`)
	if err != nil {
		return nil, mapError(err)
	}
	defer rows.Close()

	datesByUser := make(map[int]map[string]bool)
	for rows.Next() {
		var userID int
		var dateStr string
		if err := rows.Scan(&userID, &dateStr); err != nil {
			return nil, mapError(err)
		}
		if datesByUser[userID] == nil {
			datesByUser[userID] = make(map[string]bool)
		}
		datesByUser[userID][dateStr] = true
	}
	if err := rows.Err(); err != nil {
		return nil, mapError(err)
	}

	streak := make(map[int]int)
	for userID, dates := range datesByUser {
		latest := today
		if !dates[dateString(today)] {
			latest = yesterday
		}
		if !dates[dateString(latest)] {
			streak[userID] = 0
			continue
		}
		count := 0
		for d := latest; dates[dateString(d)]; d = d.AddDate(0, 0, -1) {
			count++
		}
		streak[userID] = count
	}

	users, err := r.ListAll(ctx)
	if err != nil {
		return nil, err
	}
	entries := make([]*domain.LeaderboardEntry, 0, len(users))
	for _, u := range users {
		entries = append(entries, &domain.LeaderboardEntry{
			UserID: u.ID, Username: u.Username, FirstName: u.FirstName,
			Score: streak[u.ID], FDBalance: u.FDBalance,
		})
	}
	sort.SliceStable(entries, func(i, j int) bool {
		if entries[i].Score != entries[j].Score {
			return entries[i].Score > entries[j].Score
		}
		return entries[i].UserID < entries[j].UserID
	})
	return paginateEntries(entries, limit, offset), nil
}

func (r *userRepository) LeaderboardBySeeds(ctx context.Context, limit, offset int) ([]*domain.LeaderboardEntry, error) {
	rows, err := queryer(ctx, r.db).QueryContext(ctx,
		`SELECT u.id, u.username, u.first_name, u.fd_balance, COALESCE(SUM(s.quantity), 0) AS total
		 FROM users u LEFT JOIN seeds s ON s.user_id = u.id
		 GROUP BY u.id, u.username, u.first_name, u.fd_balance
		 ORDER BY total DESC, u.id ASC LIMIT ? OFFSET ?`, limit, offset)
	if err != nil {
		return nil, mapError(err)
	}
	defer rows.Close()
	entries := make([]*domain.LeaderboardEntry, 0)
	for rows.Next() {
		e := &domain.LeaderboardEntry{}
		if err := rows.Scan(&e.UserID, &e.Username, &e.FirstName, &e.FDBalance, &e.Score); err != nil {
			return nil, mapError(err)
		}
		entries = append(entries, e)
	}
	if err := rows.Err(); err != nil {
		return nil, mapError(err)
	}
	return entries, nil
}

func paginateEntries(entries []*domain.LeaderboardEntry, limit, offset int) []*domain.LeaderboardEntry {
	if offset >= len(entries) {
		return make([]*domain.LeaderboardEntry, 0)
	}
	entries = entries[offset:]
	if limit < len(entries) {
		entries = entries[:limit]
	}
	return entries
}

func (r *userRepository) ListAll(ctx context.Context) ([]*domain.User, error) {
	rows, err := queryer(ctx, r.db).QueryContext(ctx, `SELECT `+userColumns+` FROM users ORDER BY id`)
	if err != nil {
		return nil, mapError(err)
	}
	defer rows.Close()
	users := make([]*domain.User, 0)
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		return nil, mapError(err)
	}
	return users, nil
}
