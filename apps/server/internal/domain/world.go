package domain

import "time"

const (
	WorldOwnerUsername   = "test-user"
	WorldMetaInitialized = "initialized"
	WorldMetaRevision    = "revision"
)

const (
	WorldFlowerStateUnwatered = "unwatered"
	WorldFlowerStateWatered   = "watered"
	WorldFlowerStateDead      = "dead"
)

type WorldFlower struct {
	ID           int       `json:"id"`
	UserFlowerID int       `json:"user_flower_id"`
	PositionX    float64   `json:"position_x"`
	PositionZ    float64   `json:"position_z"`
	CreatedAt    time.Time `json:"created_at"`
}

type WorldSnapshot struct {
	Type     string                `json:"type"`
	Revision int64                 `json:"revision"`
	Owner    string                `json:"owner"`
	Flowers  []WorldSnapshotFlower `json:"flowers"`
}

type WorldSnapshotFlower struct {
	UserFlowerID  int        `json:"user_flower_id"`
	FlowerID      int        `json:"flower_id"`
	ImagePath     string     `json:"image_path"`
	Day           int        `json:"day"`
	State         string     `json:"state"`
	IsDried       bool       `json:"is_dried"`
	DriedAt       *time.Time `json:"dried_at"`
	LastWateredAt *time.Time `json:"last_watered_at"`
	TotalFD       int        `json:"total_fd"`
	PositionX     float64    `json:"position_x"`
	PositionZ     float64    `json:"position_z"`
}

type WorldInitialFlower struct {
	FlowerID  int
	PositionX float64
	PositionZ float64
	State     string // unwatered, watered, dead
}

// InitialWorldFlowers is the shared world layout matching the sphere client.
var InitialWorldFlowers = []WorldInitialFlower{
	{FlowerID: 1, PositionX: -3, PositionZ: -2, State: WorldFlowerStateUnwatered},
	{FlowerID: 2, PositionX: 0, PositionZ: -2, State: WorldFlowerStateWatered},
	{FlowerID: 3, PositionX: 3, PositionZ: -2, State: WorldFlowerStateUnwatered},
	{FlowerID: 1, PositionX: -3, PositionZ: 2, State: WorldFlowerStateUnwatered},
	{FlowerID: 2, PositionX: 0, PositionZ: 2, State: WorldFlowerStateDead},
	{FlowerID: 3, PositionX: 3, PositionZ: 2, State: WorldFlowerStateUnwatered},
}
