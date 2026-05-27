package models

type ServiceProduct struct {
	ID              int     `db:"id" json:"id"`
	ServiceID       int     `db:"service_id" json:"service_id"`
	ProductID       int     `db:"product_id" json:"product_id"`
	Name            string  `db:"name" json:"name"`
	QuantityUsed    float64 `db:"quantity_used" json:"quantity_used"`
	UnitCostAtTime  float64 `db:"unit_cost_at_time" json:"unit_cost_at_time"`
	SalePriceAtTime float64 `db:"sale_price_at_time" json:"sale_price_at_time"`
	CreatedAt       string  `db:"created_at" json:"created_at"`
	UpdatedAt       string  `db:"updated_at" json:"updated_at"`
}
