package domain

import (
	"encoding/json"
	"time"
)

type User struct {
	ID           int       `json:"id"`
	Username     string    `json:"username"`
	PasswordHash string    `json:"-"`
	FirstName    string    `json:"first_name"`
	TelegramID   *string   `json:"telegram_id,omitempty"`
	FDBalance    int       `json:"fd_balance"`
	CreatedAt    time.Time `json:"created_at"`
}

type Flower struct {
	ID        int       `json:"id"`
	Season    int       `json:"season"`
	ImagePath string    `json:"image_path"`
	CreatedAt time.Time `json:"created_at"`
}

type UserFlower struct {
	ID            int        `json:"id"`
	UserID        int        `json:"user_id"`
	FlowerID      int        `json:"flower_id"`
	Day           int        `json:"day"`
	LastWateredAt *time.Time `json:"last_watered_at,omitempty"`
	IsDried       bool       `json:"is_dried"`
	DriedAt       *time.Time `json:"dried_at,omitempty"`
	IsHidden      bool       `json:"is_hidden"`
	CreatedAt     time.Time  `json:"created_at"`
}

// TotalFD returns total FD earned by the flower over its lifetime: day*(day+1)/2.
func (uf *UserFlower) TotalFD() int {
	return uf.Day * (uf.Day + 1) / 2
}

func (uf UserFlower) MarshalJSON() ([]byte, error) {
	type alias UserFlower
	return json.Marshal(struct {
		alias
		TotalFD int `json:"total_fd"`
	}{alias: alias(uf), TotalFD: uf.TotalFD()})
}

type Seed struct {
	ID       int `json:"id"`
	UserID   int `json:"user_id"`
	FlowerID int `json:"flower_id"`
	Quantity int `json:"quantity"`
}

type Notification struct {
	ID        int             `json:"id"`
	UserID    int             `json:"user_id"`
	Type      string          `json:"type"`
	Payload   json.RawMessage `json:"payload" swaggertype:"object"`
	IsRead    bool            `json:"is_read"`
	CreatedAt time.Time       `json:"created_at"`
}

type LeaderboardEntry struct {
	Rank      int    `json:"rank"`
	UserID    int    `json:"user_id"`
	Username  string `json:"username"`
	FirstName string `json:"first_name"`
	Score     int    `json:"score"`
	FDBalance int    `json:"fd_balance"`
}
