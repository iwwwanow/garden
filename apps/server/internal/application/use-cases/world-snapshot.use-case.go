package usecases

import (
	"context"

	"github.com/iwwwanow/garden/apps/server/internal/application/ports"
	"github.com/iwwwanow/garden/apps/server/internal/application/repositories"
	"github.com/iwwwanow/garden/apps/server/internal/domain"
)

type GetWorldSnapshotUseCase struct {
	users       repositories.UserRepository
	userFlowers repositories.UserFlowerRepository
	flowers     repositories.FlowerRepository
	world       repositories.WorldRepository
	waterings   repositories.WateringRepository
	clock       ports.Clock
}

func NewGetWorldSnapshotUseCase(
	users repositories.UserRepository,
	userFlowers repositories.UserFlowerRepository,
	flowers repositories.FlowerRepository,
	world repositories.WorldRepository,
	waterings repositories.WateringRepository,
	clock ports.Clock,
) *GetWorldSnapshotUseCase {
	return &GetWorldSnapshotUseCase{
		users: users, userFlowers: userFlowers, flowers: flowers,
		world: world, waterings: waterings, clock: clock,
	}
}

func (uc *GetWorldSnapshotUseCase) Execute(ctx context.Context, viewerUserID int) (*domain.WorldSnapshot, error) {
	owner, err := uc.users.GetByUsername(ctx, domain.WorldOwnerUsername)
	if err != nil {
		return nil, err
	}
	templates, err := uc.flowers.ListAll(ctx)
	if err != nil {
		return nil, err
	}
	imageByFlowerID := make(map[int]string, len(templates))
	for _, f := range templates {
		imageByFlowerID[f.ID] = f.ImagePath
	}
	ownerFlowers, err := uc.userFlowers.ListByUserID(ctx, owner.ID)
	if err != nil {
		return nil, err
	}
	placements, err := uc.world.ListFlowers(ctx)
	if err != nil {
		return nil, err
	}
	placementByID := make(map[int]*domain.WorldFlower, len(placements))
	occupied := make(map[gridCell]bool, len(placements))
	for _, p := range placements {
		placementByID[p.UserFlowerID] = p
		occupied[cellKey(p.PositionX, p.PositionZ)] = true
	}
	revision, err := uc.world.Revision(ctx)
	if err != nil {
		return nil, err
	}
	today := uc.clock.Today()

	flowers := make([]domain.WorldSnapshotFlower, 0, len(ownerFlowers))
	for _, uf := range ownerFlowers {
		if viewerUserID != owner.ID && uf.IsDried && uf.IsHidden {
			continue
		}
		pos := placementByID[uf.ID]
		if pos == nil {
			x, z := fallbackPosition(occupied)
			occupied[cellKey(x, z)] = true
			pos = &domain.WorldFlower{UserFlowerID: uf.ID, PositionX: x, PositionZ: z}
		}
		state := domain.WorldFlowerStateUnwatered
		if uf.IsDried {
			state = domain.WorldFlowerStateDead
		} else {
			watered, err := uc.waterings.AnyOnDate(ctx, uf.ID, today)
			if err != nil {
				return nil, err
			}
			if watered {
				state = domain.WorldFlowerStateWatered
			}
		}
		flowers = append(flowers, domain.WorldSnapshotFlower{
			UserFlowerID:  uf.ID,
			FlowerID:      uf.FlowerID,
			ImagePath:     imageByFlowerID[uf.FlowerID],
			Day:           uf.Day,
			State:         state,
			IsDried:       uf.IsDried,
			DriedAt:       uf.DriedAt,
			LastWateredAt: uf.LastWateredAt,
			TotalFD:       uf.TotalFD(),
			PositionX:     pos.PositionX,
			PositionZ:     pos.PositionZ,
		})
	}
	return &domain.WorldSnapshot{
		Type:     "snapshot",
		Revision: revision,
		Owner:    owner.Username,
		Flowers:  flowers,
	}, nil
}
