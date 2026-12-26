package handlers

import "time"

// ErrorResponse is the JSON error envelope returned by all handlers.
type ErrorResponse struct {
	Error string `json:"error" example:"invalid request body"`
}

// StatusResponse is the standard success response for action endpoints.
type StatusResponse struct {
	Status string `json:"status" example:"ok"`
}

type RegisterRequest struct {
	Username  string `json:"username" example:"alice"`
	Password  string `json:"password" example:"secret1"`
	FirstName string `json:"first_name" example:"Alice"`
}

type LoginRequest struct {
	Username string `json:"username" example:"alice"`
	Password string `json:"password" example:"secret1"`
}

type LoginResponse struct {
	Token string       `json:"token"`
	User  UserResponse `json:"user"`
}

type UpdateMeRequest struct {
	FirstName string `json:"first_name" example:"Alice"`
}

type PlantFlowerRequest struct {
	FlowerID int `json:"flower_id" example:"1"`
}

type UpdateVisibilityRequest struct {
	Hidden bool `json:"hidden" example:"true"`
}

type ShareSeedsRequest struct {
	ToUserID int `json:"to_user_id" example:"2"`
	FlowerID int `json:"flower_id" example:"1"`
	Quantity int `json:"quantity" example:"1"`
}

type RequestSeedsRequest struct {
	Username string `json:"username" example:"alice"`
	FlowerID int    `json:"flower_id" example:"1"`
}

type UserResponse struct {
	ID         int       `json:"id"`
	Username   string    `json:"username"`
	FirstName  string    `json:"first_name"`
	TelegramID *string   `json:"telegram_id,omitempty"`
	FDBalance  int       `json:"fd_balance"`
	CreatedAt  time.Time `json:"created_at"`
}

type FlowerResponse struct {
	ID        int       `json:"id"`
	Season    int       `json:"season"`
	ImagePath string    `json:"image_path"`
	CreatedAt time.Time `json:"created_at"`
}

type UserFlowerResponse struct {
	ID            int        `json:"id"`
	UserID        int        `json:"user_id"`
	FlowerID      int        `json:"flower_id"`
	Day           int        `json:"day"`
	LastWateredAt *time.Time `json:"last_watered_at,omitempty"`
	IsDried       bool       `json:"is_dried"`
	DriedAt       *time.Time `json:"dried_at,omitempty"`
	IsHidden      bool       `json:"is_hidden"`
	CreatedAt     time.Time  `json:"created_at"`
	TotalFD       int        `json:"total_fd"`
}

type SeedResponse struct {
	ID       int `json:"id"`
	UserID   int `json:"user_id"`
	FlowerID int `json:"flower_id"`
	Quantity int `json:"quantity"`
}

type NotificationResponse struct {
	ID        int            `json:"id"`
	UserID    int            `json:"user_id"`
	Type      string         `json:"type" enums:"flower_watered,seeds_received,flower_dried,seed_earned,watering_requested,seeds_requested"`
	Payload   map[string]any `json:"payload"`
	IsRead    bool           `json:"is_read"`
	CreatedAt time.Time      `json:"created_at"`
}

type LeaderboardEntryResponse struct {
	Rank      int    `json:"rank"`
	UserID    int    `json:"user_id"`
	Username  string `json:"username"`
	FirstName string `json:"first_name"`
	Score     int    `json:"score"`
	FDBalance int    `json:"fd_balance"`
}

type MeResponse struct {
	User    UserResponse         `json:"user"`
	Flowers []UserFlowerResponse `json:"flowers"`
	Seeds   []SeedResponse       `json:"seeds"`
}

type WorldResetResponse struct {
	Status   string `json:"status" example:"ok"`
	Revision int64  `json:"revision" example:"1"`
}
