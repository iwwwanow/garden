package repositories

import (
	"context"
	"database/sql"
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
	var users []*domain.User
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

func (r *userRepository) ListAll(ctx context.Context) ([]*domain.User, error) {
	rows, err := queryer(ctx, r.db).QueryContext(ctx, `SELECT `+userColumns+` FROM users ORDER BY id`)
	if err != nil {
		return nil, mapError(err)
	}
	defer rows.Close()
	var users []*domain.User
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
