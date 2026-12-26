package usecases

import (
	"context"
	"encoding/json"
	"sync"

	"github.com/iwwwanow/garden/apps/server/internal/application/ports"
	"github.com/iwwwanow/garden/apps/server/internal/application/repositories"
	"github.com/iwwwanow/garden/apps/server/internal/domain"
)

// WorldCoordinator serializes all garden/world mutations, snapshot builds,
// revision increments and broadcasts within the single server process.
type WorldCoordinator struct {
	mu          sync.Mutex
	world       repositories.WorldRepository
	users       repositories.UserRepository
	userFlowers repositories.UserFlowerRepository
	snapshot    *GetWorldSnapshotUseCase
	notifier    ports.WorldNotifier
}

func NewWorldCoordinator(
	world repositories.WorldRepository,
	users repositories.UserRepository,
	userFlowers repositories.UserFlowerRepository,
	snapshot *GetWorldSnapshotUseCase,
	notifier ports.WorldNotifier,
) *WorldCoordinator {
	return &WorldCoordinator{
		world: world, users: users, userFlowers: userFlowers,
		snapshot: snapshot, notifier: notifier,
	}
}

// Mutate runs fn under the coordinator lock, reconciles layout, bumps the
// revision and broadcasts a fresh snapshot after garden.db committed.
func (c *WorldCoordinator) Mutate(ctx context.Context, fn func(context.Context) error) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := fn(ctx); err != nil {
		return err
	}
	owner, err := c.users.GetByUsername(ctx, domain.WorldOwnerUsername)
	if err != nil {
		return err
	}
	flowers, err := c.userFlowers.ListByUserID(ctx, owner.ID)
	if err != nil {
		return err
	}
	err = c.world.WithinTx(ctx, func(txCtx context.Context) error {
		if _, err := syncWorldLayoutInTx(txCtx, c.world, owner.ID, flowers); err != nil {
			return err
		}
		_, err := c.world.IncrementRevision(txCtx)
		return err
	})
	if err != nil {
		return err
	}
	return c.broadcastLocked(ctx)
}

// Reset runs a reset function that already updates world meta and revision in
// its own world transaction, then broadcasts the resulting snapshot.
func (c *WorldCoordinator) Reset(ctx context.Context, fn func(context.Context) (int64, error)) (int64, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	revision, err := fn(ctx)
	if err != nil {
		return 0, err
	}
	if err := c.broadcastLocked(ctx); err != nil {
		return revision, err
	}
	return revision, nil
}

// CurrentSnapshot returns the current snapshot serialized for a viewer.
func (c *WorldCoordinator) CurrentSnapshot(ctx context.Context, viewerUserID int) ([]byte, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.snapshotJSONLocked(ctx, viewerUserID)
}

func (c *WorldCoordinator) snapshotJSONLocked(ctx context.Context, viewerUserID int) ([]byte, error) {
	snap, err := c.snapshot.Execute(ctx, viewerUserID)
	if err != nil {
		return nil, err
	}
	return json.Marshal(snap)
}

func (c *WorldCoordinator) broadcastLocked(ctx context.Context) error {
	if c.notifier == nil {
		return nil
	}
	viewers := c.notifier.ViewerIDs()
	if len(viewers) == 0 {
		return nil
	}
	snapshots := make(map[int][]byte, len(viewers))
	for _, viewerID := range viewers {
		if _, ok := snapshots[viewerID]; ok {
			continue
		}
		data, err := c.snapshotJSONLocked(ctx, viewerID)
		if err != nil {
			return err
		}
		snapshots[viewerID] = data
	}
	c.notifier.PublishSnapshots(ctx, snapshots)
	return nil
}
