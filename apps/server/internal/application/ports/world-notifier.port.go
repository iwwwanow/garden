package ports

import "context"

// WorldNotifier delivers serialized world snapshots to connected WebSocket clients.
type WorldNotifier interface {
	ViewerIDs() []int
	PublishSnapshots(ctx context.Context, snapshots map[int][]byte)
}
