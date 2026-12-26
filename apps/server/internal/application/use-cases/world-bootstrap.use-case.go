package usecases

import (
	"context"
	"errors"

	"github.com/iwwwanow/garden/apps/server/internal/application/ports"
	"github.com/iwwwanow/garden/apps/server/internal/application/repositories"
	"github.com/iwwwanow/garden/apps/server/internal/domain"
)

const (
	testUserPassword  = "test-user"
	testUserFirstName = "Test User"
)

// EnsureTestUserUseCase creates the temporary shared-world owner account when
// it does not exist. Existing accounts are never modified.
type EnsureTestUserUseCase struct {
	users  repositories.UserRepository
	hasher ports.PasswordHasher
	clock  ports.Clock
}

func NewEnsureTestUserUseCase(users repositories.UserRepository, hasher ports.PasswordHasher, clock ports.Clock) *EnsureTestUserUseCase {
	return &EnsureTestUserUseCase{users: users, hasher: hasher, clock: clock}
}

func (uc *EnsureTestUserUseCase) Execute(ctx context.Context) (*domain.User, bool, error) {
	user, err := uc.users.GetByUsername(ctx, domain.WorldOwnerUsername)
	if err == nil {
		return user, false, nil
	}
	if !errors.Is(err, domain.ErrNotFound) {
		return nil, false, err
	}
	hash, err := uc.hasher.Hash(testUserPassword)
	if err != nil {
		return nil, false, err
	}
	created, err := uc.users.Create(ctx, domain.WorldOwnerUsername, hash, testUserFirstName, uc.clock.Now())
	if err != nil {
		if errors.Is(err, domain.ErrConflict) || errors.Is(err, domain.ErrUsernameTaken) {
			existing, getErr := uc.users.GetByUsername(ctx, domain.WorldOwnerUsername)
			if getErr != nil {
				return nil, false, getErr
			}
			return existing, false, nil
		}
		return nil, false, err
	}
	return created, true, nil
}

// WorldInitializer reconciles garden.db and world.db on startup: it ensures the
// test-user account, initializes the shared world once, and repairs placements.
type WorldInitializer struct {
	ensureUser  *EnsureTestUserUseCase
	userFlowers repositories.UserFlowerRepository
	world       repositories.WorldRepository
	reset       *ResetWorldUseCase
}

func NewWorldInitializer(
	ensureUser *EnsureTestUserUseCase,
	userFlowers repositories.UserFlowerRepository,
	world repositories.WorldRepository,
	reset *ResetWorldUseCase,
) *WorldInitializer {
	return &WorldInitializer{ensureUser: ensureUser, userFlowers: userFlowers, world: world, reset: reset}
}

func (uc *WorldInitializer) Execute(ctx context.Context) error {
	owner, created, err := uc.ensureUser.Execute(ctx)
	if err != nil {
		return err
	}
	initializedRaw, ok, err := uc.world.GetMeta(ctx, domain.WorldMetaInitialized)
	if err != nil {
		return err
	}
	initialized := ok && initializedRaw == "1"
	flowers, err := uc.userFlowers.ListByUserID(ctx, owner.ID)
	if err != nil {
		return err
	}
	if created || (!initialized && len(flowers) == 0) {
		_, err := uc.reset.Execute(ctx)
		return err
	}
	return uc.world.WithinTx(ctx, func(txCtx context.Context) error {
		changed, err := syncWorldLayoutInTx(txCtx, uc.world, owner.ID, flowers)
		if err != nil {
			return err
		}
		if !initialized {
			if err := uc.world.SetMeta(txCtx, domain.WorldMetaInitialized, "1"); err != nil {
				return err
			}
			changed = true
		}
		if changed {
			if _, err := uc.world.IncrementRevision(txCtx); err != nil {
				return err
			}
		}
		return nil
	})
}

// ResetWorldUseCase resets the shared world and the test-user garden to the
// initial six-flower state. Accounts, tick_runs and other users are preserved.
type ResetWorldUseCase struct {
	tx          repositories.Transactor
	maintenance repositories.MaintenanceRepository
	users       repositories.UserRepository
	userFlowers repositories.UserFlowerRepository
	waterings   repositories.WateringRepository
	world       repositories.WorldRepository
	clock       ports.Clock
}

func NewResetWorldUseCase(
	tx repositories.Transactor,
	maintenance repositories.MaintenanceRepository,
	users repositories.UserRepository,
	userFlowers repositories.UserFlowerRepository,
	waterings repositories.WateringRepository,
	world repositories.WorldRepository,
	clock ports.Clock,
) *ResetWorldUseCase {
	return &ResetWorldUseCase{
		tx: tx, maintenance: maintenance, users: users, userFlowers: userFlowers,
		waterings: waterings, world: world, clock: clock,
	}
}

func (uc *ResetWorldUseCase) Execute(ctx context.Context) (int64, error) {
	owner, err := uc.users.GetByUsername(ctx, domain.WorldOwnerUsername)
	if err != nil {
		return 0, err
	}
	now := uc.clock.Now()
	today := uc.clock.Today()
	placements := make([]*domain.WorldFlower, 0, len(domain.InitialWorldFlowers))

	err = uc.tx.WithinTx(ctx, func(txCtx context.Context) error {
		if err := uc.maintenance.ResetUserGarden(txCtx, owner.ID); err != nil {
			return err
		}
		for _, initFlower := range domain.InitialWorldFlowers {
			created, err := uc.userFlowers.Create(txCtx, owner.ID, initFlower.FlowerID, now)
			if err != nil {
				return err
			}
			switch initFlower.State {
			case domain.WorldFlowerStateWatered:
				if err := uc.waterings.Record(txCtx, created.ID, owner.ID, today); err != nil {
					return err
				}
				if err := uc.userFlowers.SetLastWatered(txCtx, created.ID, today); err != nil {
					return err
				}
			case domain.WorldFlowerStateDead:
				if err := uc.userFlowers.SetDried(txCtx, created.ID, now); err != nil {
					return err
				}
			}
			placements = append(placements, &domain.WorldFlower{
				UserFlowerID: created.ID,
				PositionX:    initFlower.PositionX,
				PositionZ:    initFlower.PositionZ,
				CreatedAt:    now,
			})
		}
		return nil
	})
	if err != nil {
		return 0, err
	}

	var revision int64
	err = uc.world.WithinTx(ctx, func(txCtx context.Context) error {
		if err := uc.world.DeleteAllFlowers(txCtx); err != nil {
			return err
		}
		for _, p := range placements {
			if err := uc.world.UpsertFlower(txCtx, p); err != nil {
				return err
			}
		}
		if err := uc.world.SetMeta(txCtx, domain.WorldMetaInitialized, "1"); err != nil {
			return err
		}
		var incErr error
		revision, incErr = uc.world.IncrementRevision(txCtx)
		return incErr
	})
	if err != nil {
		return 0, err
	}
	return revision, nil
}
