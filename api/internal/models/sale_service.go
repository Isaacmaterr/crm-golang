package models

type SaleService struct {
	ID        int     `db:"id" json:"id"`
	SaleID    int     `db:"sale_id" json:"sale_id"`
	ServiceID int     `db:"service_id" json:"service_id"`
	Name      string  `db:"name" json:"name"`
	Price     float64 `db:"price" json:"price"`
	CreatedAt string  `db:"created_at" json:"created_at"`
	UpdatedAt string  `db:"updated_at" json:"updated_at"`
}
