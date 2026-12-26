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
	logger      ports.Logger
}

func NewWorldCoordinator(
	world repositories.WorldRepository,
	users repositories.UserRepository,
	userFlowers repositories.UserFlowerRepository,
	snapshot *GetWorldSnapshotUseCase,
	notifier ports.WorldNotifier,
	logger ports.Logger,
) *WorldCoordinator {
	return &WorldCoordinator{
		world: world, users: users, userFlowers: userFlowers,
		snapshot: snapshot, notifier: notifier, logger: logger,
	}
}

// Mutate runs fn under the coordinator lock, reconciles layout, bumps the
// revision and broadcasts a fresh snapshot after garden.db committed.
// Failures after fn committed are logged but not returned as mutation errors.
func (c *WorldCoordinator) Mutate(ctx context.Context, fn func(context.Context) error) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := fn(ctx); err != nil {
		return err
	}
	if err := c.syncAndBumpLocked(ctx); err != nil {
		c.logError("world sync after mutation failed", "error", err.Error())
	}
	if err := c.broadcastLocked(ctx); err != nil {
		c.logError("world broadcast failed", "error", err.Error())
	}
	return nil
}

// Exclusive serializes a garden mutation that does not change the shared world.
func (c *WorldCoordinator) Exclusive(ctx context.Context, fn func(context.Context) error) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return fn(ctx)
}

// Reset runs a reset function that already updates world meta and revision in
// its own world transaction, then broadcasts the resulting snapshot.
// A broadcast failure is logged without turning a committed reset into an error.
func (c *WorldCoordinator) Reset(ctx context.Context, fn func(context.Context) (int64, error)) (int64, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	revision, err := fn(ctx)
	if err != nil {
		return 0, err
	}
	if err := c.broadcastLocked(ctx); err != nil {
		c.logError("world broadcast after reset failed", "error", err.Error())
	}
	return revision, nil
}

// CurrentSnapshot returns the current revision and serialized snapshot for a viewer.
func (c *WorldCoordinator) CurrentSnapshot(ctx context.Context, viewerUserID int) (int64, []byte, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	snap, err := c.snapshot.Execute(ctx, viewerUserID)
	if err != nil {
		return 0, nil, err
	}
	data, err := json.Marshal(snap)
	if err != nil {
		return 0, nil, err
	}
	return snap.Revision, data, nil
}

func (c *WorldCoordinator) syncAndBumpLocked(ctx context.Context) error {
	owner, err := c.users.GetByUsername(ctx, domain.WorldOwnerUsername)
	if err != nil {
		return err
	}
	flowers, err := c.userFlowers.ListByUserID(ctx, owner.ID)
	if err != nil {
		return err
	}
	return c.world.WithinTx(ctx, func(txCtx context.Context) error {
		if _, err := syncWorldLayoutInTx(txCtx, c.world, owner.ID, flowers); err != nil {
			return err
		}
		_, err := c.world.IncrementRevision(txCtx)
		return err
	})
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
	var revision int64
	for _, viewerID := range viewers {
		if _, ok := snapshots[viewerID]; ok {
			continue
		}
		snap, err := c.snapshot.Execute(ctx, viewerID)
		if err != nil {
			return err
		}
		data, err := json.Marshal(snap)
		if err != nil {
			return err
		}
		revision = snap.Revision
		snapshots[viewerID] = data
	}
	c.notifier.PublishSnapshots(ctx, revision, snapshots)
	return nil
}

func (c *WorldCoordinator) logError(msg string, args ...any) {
	if c.logger != nil {
		c.logger.Error(msg, args...)
	}
}
