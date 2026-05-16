package models

type Product struct {
	ID              int     `db:"id" json:"id"`
	Name            string  `db:"name" json:"name"`
	Description     string  `db:"description" json:"description"`
	Category        string  `db:"category" json:"category"`
	Brand           string  `db:"brand" json:"brand"`
	StockQuantity   float64 `db:"stock_quantity" json:"stock_quantity"`
	MinimumQuantity float64 `db:"minimum_quantity" json:"minimum_quantity"`
	UnitOfMeasure   string  `db:"unit_of_measure" json:"unit_of_measure"`
	UnitCost        float64 `db:"unit_cost" json:"unit_cost"`
	SalePrice       float64 `db:"sale_price" json:"sale_price"`
	ProfitMargin    float64 `db:"profit_margin" json:"profit_margin"`
	Supplier        string  `db:"supplier" json:"supplier"`
	ExpiryDate      string  `db:"expiry_date" json:"expiry_date"`
	Active          bool    `db:"active" json:"active"`
	CreatedAt       string  `db:"created_at" json:"created_at"`
	UpdatedAt       string  `db:"updated_at" json:"updated_at"`
}
