package repositories

import (
	"context"
	"database/sql"

	"github.com/iwwwanow/garden/apps/server/internal/domain"
)

type SeedRepository interface {
	ListByUserID(ctx context.Context, userID int) ([]*domain.Seed, error)
	GetByUserAndFlower(ctx context.Context, userID, flowerID int) (*domain.Seed, error)
	Upsert(ctx context.Context, userID, flowerID, delta int) error
}

type seedRepository struct {
	db *sql.DB
}

func NewSeedRepository(db *sql.DB) SeedRepository {
	return &seedRepository{db: db}
}

func (r *seedRepository) ListByUserID(ctx context.Context, userID int) ([]*domain.Seed, error) {
	rows, err := queryer(ctx, r.db).QueryContext(ctx,
		`SELECT id, user_id, flower_id, quantity FROM seeds WHERE user_id = ? ORDER BY flower_id`,
		userID,
	)
	if err != nil {
		return nil, mapError(err)
	}
	defer rows.Close()
	seeds := make([]*domain.Seed, 0)
	for rows.Next() {
		s := &domain.Seed{}
		if err := rows.Scan(&s.ID, &s.UserID, &s.FlowerID, &s.Quantity); err != nil {
			return nil, mapError(err)
		}
		seeds = append(seeds, s)
	}
	if err := rows.Err(); err != nil {
		return nil, mapError(err)
	}
	return seeds, nil
}

func (r *seedRepository) GetByUserAndFlower(ctx context.Context, userID, flowerID int) (*domain.Seed, error) {
	s := &domain.Seed{}
	err := queryer(ctx, r.db).QueryRowContext(ctx,
		`SELECT id, user_id, flower_id, quantity FROM seeds WHERE user_id = ? AND flower_id = ?`,
		userID, flowerID,
	).Scan(&s.ID, &s.UserID, &s.FlowerID, &s.Quantity)
	if err != nil {
		return nil, mapError(err)
	}
	return s, nil
}

// Upsert adds delta to the seed quantity (delta can be negative for spending).
func (r *seedRepository) Upsert(ctx context.Context, userID, flowerID, delta int) error {
	_, err := queryer(ctx, r.db).ExecContext(ctx,
		`INSERT INTO seeds (user_id, flower_id, quantity)
		 VALUES (?, ?, ?)
		 ON CONFLICT (user_id, flower_id)
		 DO UPDATE SET quantity = seeds.quantity + excluded.quantity`,
		userID, flowerID, delta,
	)
	return mapError(err)
}
