package repositories

import (
	"context"
	"database/sql"

	"github.com/iwwwanow/garden/apps/server/internal/domain"
)

type FlowerRepository interface {
	GetByID(ctx context.Context, id int) (*domain.Flower, error)
	ListAll(ctx context.Context) ([]*domain.Flower, error)
}

type flowerRepository struct {
	db *sql.DB
}

func NewFlowerRepository(db *sql.DB) FlowerRepository {
	return &flowerRepository{db: db}
}

func scanFlower(row interface{ Scan(...any) error }) (*domain.Flower, error) {
	f := &domain.Flower{}
	var createdAt string
	if err := row.Scan(&f.ID, &f.Season, &f.ImagePath, &createdAt); err != nil {
		return nil, mapError(err)
	}
	t, err := parseTime(createdAt)
	if err != nil {
		return nil, err
	}
	f.CreatedAt = t
	return f, nil
}

func (r *flowerRepository) GetByID(ctx context.Context, id int) (*domain.Flower, error) {
	return scanFlower(queryer(ctx, r.db).QueryRowContext(ctx,
		`SELECT id, season, image_path, created_at FROM flowers WHERE id = ?`, id,
	))
}

func (r *flowerRepository) ListAll(ctx context.Context) ([]*domain.Flower, error) {
	rows, err := queryer(ctx, r.db).QueryContext(ctx,
		`SELECT id, season, image_path, created_at FROM flowers ORDER BY id`)
	if err != nil {
		return nil, mapError(err)
	}
	defer rows.Close()
	flowers := make([]*domain.Flower, 0)
	for rows.Next() {
		f, err := scanFlower(rows)
		if err != nil {
			return nil, err
		}
		flowers = append(flowers, f)
	}
	if err := rows.Err(); err != nil {
		return nil, mapError(err)
	}
	return flowers, nil
}
