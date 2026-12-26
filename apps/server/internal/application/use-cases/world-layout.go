package usecases

import (
	"context"

	"github.com/iwwwanow/garden/apps/server/internal/application/repositories"
	"github.com/iwwwanow/garden/apps/server/internal/domain"
)

type gridCell struct {
	x float64
	z float64
}

var initialCells = func() []gridCell {
	cells := make([]gridCell, 0, len(domain.InitialWorldFlowers))
	for _, f := range domain.InitialWorldFlowers {
		cells = append(cells, gridCell{x: f.PositionX, z: f.PositionZ})
	}
	return cells
}()

func cellKey(x, z float64) gridCell { return gridCell{x: x, z: z} }

// fallbackPosition picks the first free deterministic cell: initial sphere cells
// first, then a fixed grid, so extra flowers receive stable positions.
func fallbackPosition(occupied map[gridCell]bool) (float64, float64) {
	for _, c := range initialCells {
		if !occupied[c] {
			return c.x, c.z
		}
	}
	for z := -8.0; z <= 8.0; z += 4 {
		for x := -9.0; x <= 9.0; x += 3 {
			c := cellKey(x, z)
			if occupied[c] {
				continue
			}
			isInitial := false
			for _, ic := range initialCells {
				if ic == c {
					isInitial = true
					break
				}
			}
			if isInitial {
				continue
			}
			return x, z
		}
	}
	// Unreachable for the supported garden size (max 64 flowers), kept as a safe fallback.
	return 0, 0
}

// syncWorldLayoutInTx reconciles world.db placements with the owner's actual
// user_flowers. It must be called with a world transaction context.
func syncWorldLayoutInTx(
	ctx context.Context,
	world repositories.WorldRepository,
	ownerID int,
	userFlowers []*domain.UserFlower,
) (bool, error) {
	valid := make(map[int]bool, len(userFlowers))
	for _, uf := range userFlowers {
		if uf.UserID == ownerID {
			valid[uf.ID] = true
		}
	}

	placements, err := world.ListFlowers(ctx)
	if err != nil {
		return false, err
	}

	changed := false
	occupied := make(map[gridCell]bool, len(placements))
	placed := make(map[int]bool, len(placements))
	for _, p := range placements {
		if !valid[p.UserFlowerID] {
			if err := world.DeleteFlower(ctx, p.UserFlowerID); err != nil {
				return changed, err
			}
			changed = true
			continue
		}
		placed[p.UserFlowerID] = true
		occupied[cellKey(p.PositionX, p.PositionZ)] = true
	}

	for _, uf := range userFlowers {
		if !valid[uf.ID] || placed[uf.ID] {
			continue
		}
		x, z := fallbackPosition(occupied)
		occupied[cellKey(x, z)] = true
		if err := world.UpsertFlower(ctx, &domain.WorldFlower{
			UserFlowerID: uf.ID,
			PositionX:    x,
			PositionZ:    z,
			CreatedAt:    uf.CreatedAt,
		}); err != nil {
			return changed, err
		}
		changed = true
	}
	return changed, nil
}
