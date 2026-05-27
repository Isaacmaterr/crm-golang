package models

type Service struct {
	ID              int              `db:"id" json:"id"`
	Name            string           `db:"name" json:"name"`
	Description     string           `db:"description" json:"description"`
	Category        string           `db:"category" json:"category"`
	DurationMinutes int              `db:"duration_minutes" json:"duration_minutes"`
	BasePrice       float64          `db:"base_price" json:"base_price"`
	Active          bool             `db:"active" json:"active"`
	CreatedAt       string           `db:"created_at" json:"created_at"`
	UpdatedAt       string           `db:"updated_at" json:"updated_at"`
	Products        []ServiceProduct `json:"products"`
}
