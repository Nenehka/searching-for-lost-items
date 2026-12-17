package domain

import "time"

type Match struct {
	ID        string    `json:"id"`
	LostID    string    `json:"lost_id"`
	FoundID   string    `json:"found_id"`
	Score     float64   `json:"score"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

type ItemPayload struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Category    string `json:"category"`
	Type        string `json:"type"`
	Location    string `json:"location"`
}
