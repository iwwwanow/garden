package repositories

import (
	"context"
	"database/sql"
	"strconv"

	"github.com/iwwwanow/garden/apps/server/internal/domain"
)

type WorldRepository interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
	ListFlowers(ctx context.Context) ([]*domain.WorldFlower, error)
	DeleteFlower(ctx context.Context, userFlowerID int) error
	DeleteAllFlowers(ctx context.Context) error
	UpsertFlower(ctx context.Context, flower *domain.WorldFlower) error
	GetMeta(ctx context.Context, key string) (string, bool, error)
	SetMeta(ctx context.Context, key, value string) error
	Revision(ctx context.Context) (int64, error)
	IncrementRevision(ctx context.Context) (int64, error)
}

type worldTxKey struct{}

func worldTxFromContext(ctx context.Context) (*sql.Tx, bool) {
	tx, ok := ctx.Value(worldTxKey{}).(*sql.Tx)
	return tx, ok
}

func worldQueryer(ctx context.Context, db *sql.DB) dbtx {
	if tx, ok := worldTxFromContext(ctx); ok {
		return tx
	}
	return db
}

type worldRepository struct {
	db *sql.DB
}

func NewWorldRepository(db *sql.DB) WorldRepository {
	return &worldRepository{db: db}
}

func (r *worldRepository) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	if _, ok := worldTxFromContext(ctx); ok {
		return fn(ctx)
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return mapError(err)
	}
	txCtx := context.WithValue(ctx, worldTxKey{}, tx)
	if err := fn(txCtx); err != nil {
		_ = tx.Rollback()
		return err
	}
	if err := tx.Commit(); err != nil {
		return mapError(err)
	}
	return nil
}

func (r *worldRepository) ListFlowers(ctx context.Context) ([]*domain.WorldFlower, error) {
	rows, err := worldQueryer(ctx, r.db).QueryContext(ctx,
		`SELECT id, user_flower_id, position_x, position_z, created_at FROM world_flowers ORDER BY id`)
	if err != nil {
		return nil, mapError(err)
	}
	defer rows.Close()
	list := make([]*domain.WorldFlower, 0)
	for rows.Next() {
		f := &domain.WorldFlower{}
		var createdAt string
		if err := rows.Scan(&f.ID, &f.UserFlowerID, &f.PositionX, &f.PositionZ, &createdAt); err != nil {
			return nil, mapError(err)
		}
		t, err := parseTime(createdAt)
		if err != nil {
			return nil, err
		}
		f.CreatedAt = t
		list = append(list, f)
	}
	if err := rows.Err(); err != nil {
		return nil, mapError(err)
	}
	return list, nil
}

func (r *worldRepository) DeleteFlower(ctx context.Context, userFlowerID int) error {
	_, err := worldQueryer(ctx, r.db).ExecContext(ctx,
		`DELETE FROM world_flowers WHERE user_flower_id = ?`, userFlowerID)
	return mapError(err)
}

func (r *worldRepository) DeleteAllFlowers(ctx context.Context) error {
	_, err := worldQueryer(ctx, r.db).ExecContext(ctx, `DELETE FROM world_flowers`)
	return mapError(err)
}

func (r *worldRepository) UpsertFlower(ctx context.Context, flower *domain.WorldFlower) error {
	_, err := worldQueryer(ctx, r.db).ExecContext(ctx,
		`INSERT INTO world_flowers (user_flower_id, position_x, position_z, created_at)
		 VALUES (?, ?, ?, ?)
		 ON CONFLICT(user_flower_id) DO UPDATE SET
		   position_x = excluded.position_x,
		   position_z = excluded.position_z`,
		flower.UserFlowerID, flower.PositionX, flower.PositionZ, formatTime(flower.CreatedAt))
	return mapError(err)
}

func (r *worldRepository) GetMeta(ctx context.Context, key string) (string, bool, error) {
	var value string
	err := worldQueryer(ctx, r.db).QueryRowContext(ctx,
		`SELECT value FROM world_meta WHERE key = ?`, key).Scan(&value)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", false, nil
		}
		return "", false, mapError(err)
	}
	return value, true, nil
}

func (r *worldRepository) SetMeta(ctx context.Context, key, value string) error {
	_, err := worldQueryer(ctx, r.db).ExecContext(ctx,
		`INSERT INTO world_meta (key, value) VALUES (?, ?)
		 ON CONFLICT(key) DO UPDATE SET value = excluded.value`, key, value)
	return mapError(err)
}

func (r *worldRepository) Revision(ctx context.Context) (int64, error) {
	value, ok, err := r.GetMeta(ctx, domain.WorldMetaRevision)
	if err != nil || !ok {
		return 0, err
	}
	rev, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0, err
	}
	return rev, nil
}

func (r *worldRepository) IncrementRevision(ctx context.Context) (int64, error) {
	if _, ok := worldTxFromContext(ctx); !ok {
		var rev int64
		err := r.WithinTx(ctx, func(txCtx context.Context) error {
			var err error
			rev, err = r.IncrementRevision(txCtx)
			return err
		})
		return rev, err
	}
	rev, err := r.Revision(ctx)
	if err != nil {
		return 0, err
	}
	rev++
	if err := r.SetMeta(ctx, domain.WorldMetaRevision, strconv.FormatInt(rev, 10)); err != nil {
		return 0, err
	}
	return rev, nil
}
