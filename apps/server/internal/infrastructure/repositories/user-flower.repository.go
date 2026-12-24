package repositories

import (
	"context"
	"database/sql"
	"time"

	"github.com/iwwwanow/garden/apps/server/internal/domain"
)

type UserFlowerRepository interface {
	Create(ctx context.Context, userID, flowerID int, createdAt time.Time) (*domain.UserFlower, error)
	GetByID(ctx context.Context, id int) (*domain.UserFlower, error)
	ListByUserID(ctx context.Context, userID int) ([]*domain.UserFlower, error)
	CountActiveByUserID(ctx context.Context, userID int) (int, error)
	CountPlantedToday(ctx context.Context, userID int, date time.Time) (int, error)
	ListActiveOnDate(ctx context.Context, date time.Time) ([]*domain.UserFlower, error)
	IncrementDay(ctx context.Context, id int) error
	SetDried(ctx context.Context, id int, driedAt time.Time) error
	SetHidden(ctx context.Context, id int, hidden bool) error
	SetLastWatered(ctx context.Context, id int, date time.Time) error
	SetLastWateredForActive(ctx context.Context, date time.Time) error
}

type userFlowerRepository struct {
	db *sql.DB
}

func NewUserFlowerRepository(db *sql.DB) UserFlowerRepository {
	return &userFlowerRepository{db: db}
}

const ufColumns = `id, user_id, flower_id, day, last_watered_at, is_dried, dried_at, is_hidden, created_at`

func scanUserFlower(row interface{ Scan(...any) error }) (*domain.UserFlower, error) {
	uf := &domain.UserFlower{}
	var lastWatered sql.NullString
	var isDried int
	var driedAt sql.NullString
	var isHidden int
	var createdAt string
	if err := row.Scan(&uf.ID, &uf.UserID, &uf.FlowerID, &uf.Day, &lastWatered, &isDried, &driedAt, &isHidden, &createdAt); err != nil {
		return nil, mapError(err)
	}
	lw, err := parseTimePtr(lastWatered)
	if err != nil {
		return nil, err
	}
	uf.LastWateredAt = lw
	uf.IsDried = isDried != 0
	da, err := parseTimePtr(driedAt)
	if err != nil {
		return nil, err
	}
	uf.DriedAt = da
	uf.IsHidden = isHidden != 0
	ct, err := parseTime(createdAt)
	if err != nil {
		return nil, err
	}
	uf.CreatedAt = ct
	return uf, nil
}

func (r *userFlowerRepository) Create(ctx context.Context, userID, flowerID int, createdAt time.Time) (*domain.UserFlower, error) {
	return scanUserFlower(queryer(ctx, r.db).QueryRowContext(ctx,
		`INSERT INTO user_flowers (user_id, flower_id, created_at) VALUES (?, ?, ?) RETURNING `+ufColumns,
		userID, flowerID, formatTime(createdAt),
	))
}

func (r *userFlowerRepository) GetByID(ctx context.Context, id int) (*domain.UserFlower, error) {
	return scanUserFlower(queryer(ctx, r.db).QueryRowContext(ctx,
		`SELECT `+ufColumns+` FROM user_flowers WHERE id = ?`, id,
	))
}

func (r *userFlowerRepository) ListByUserID(ctx context.Context, userID int) ([]*domain.UserFlower, error) {
	rows, err := queryer(ctx, r.db).QueryContext(ctx,
		`SELECT `+ufColumns+` FROM user_flowers WHERE user_id = ? ORDER BY created_at, id`, userID,
	)
	if err != nil {
		return nil, mapError(err)
	}
	defer rows.Close()
	list := make([]*domain.UserFlower, 0)
	for rows.Next() {
		uf, err := scanUserFlower(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, uf)
	}
	if err := rows.Err(); err != nil {
		return nil, mapError(err)
	}
	return list, nil
}

func (r *userFlowerRepository) CountActiveByUserID(ctx context.Context, userID int) (int, error) {
	var count int
	err := queryer(ctx, r.db).QueryRowContext(ctx,
		`SELECT COUNT(*) FROM user_flowers WHERE user_id = ? AND is_dried = 0`, userID,
	).Scan(&count)
	return count, mapError(err)
}

func (r *userFlowerRepository) CountPlantedToday(ctx context.Context, userID int, date time.Time) (int, error) {
	day := date.UTC().Truncate(24 * time.Hour)
	start := formatTime(day)
	end := formatTime(day.AddDate(0, 0, 1))
	var count int
	err := queryer(ctx, r.db).QueryRowContext(ctx,
		`SELECT COUNT(*) FROM user_flowers WHERE user_id = ? AND created_at >= ? AND created_at < ?`,
		userID, start, end,
	).Scan(&count)
	return count, mapError(err)
}

func (r *userFlowerRepository) ListActiveOnDate(ctx context.Context, date time.Time) ([]*domain.UserFlower, error) {
	day := date.UTC().Truncate(24 * time.Hour)
	upper := formatTime(day.AddDate(0, 0, 1))
	rows, err := queryer(ctx, r.db).QueryContext(ctx,
		`SELECT `+ufColumns+` FROM user_flowers WHERE is_dried = 0 AND created_at < ? ORDER BY id`, upper,
	)
	if err != nil {
		return nil, mapError(err)
	}
	defer rows.Close()
	list := make([]*domain.UserFlower, 0)
	for rows.Next() {
		uf, err := scanUserFlower(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, uf)
	}
	if err := rows.Err(); err != nil {
		return nil, mapError(err)
	}
	return list, nil
}

func (r *userFlowerRepository) IncrementDay(ctx context.Context, id int) error {
	_, err := queryer(ctx, r.db).ExecContext(ctx,
		`UPDATE user_flowers SET day = day + 1 WHERE id = ?`, id,
	)
	return mapError(err)
}

func (r *userFlowerRepository) SetDried(ctx context.Context, id int, driedAt time.Time) error {
	_, err := queryer(ctx, r.db).ExecContext(ctx,
		`UPDATE user_flowers SET is_dried = 1, dried_at = ? WHERE id = ?`, formatTime(driedAt), id,
	)
	return mapError(err)
}

func (r *userFlowerRepository) SetHidden(ctx context.Context, id int, hidden bool) error {
	val := 0
	if hidden {
		val = 1
	}
	_, err := queryer(ctx, r.db).ExecContext(ctx,
		`UPDATE user_flowers SET is_hidden = ? WHERE id = ?`, val, id,
	)
	return mapError(err)
}

func (r *userFlowerRepository) SetLastWatered(ctx context.Context, id int, date time.Time) error {
	_, err := queryer(ctx, r.db).ExecContext(ctx,
		`UPDATE user_flowers SET last_watered_at = ? WHERE id = ?`, dateString(date), id,
	)
	return mapError(err)
}

func (r *userFlowerRepository) SetLastWateredForActive(ctx context.Context, date time.Time) error {
	_, err := queryer(ctx, r.db).ExecContext(ctx,
		`UPDATE user_flowers SET last_watered_at = ? WHERE is_dried = 0`, dateString(date),
	)
	return mapError(err)
}
