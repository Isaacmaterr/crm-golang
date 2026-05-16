package validations

type UserList struct {
	Page     int `json:"page" binding:"required,min=1"`
	PageSize int `json:"page_size" binding:"required,min=1"`
}
type UserUpdated struct {
	Nick      string `json:"nick" binding:"required,min=1"`
	Activated int    `json:"activated" binding:"required,min=1"`
}

type UserCreated struct {
	Nick     string `json:"nick" binding:"required,min=5"`
	Password string `json:"password" binding:"required,min=5"`
	Username string `json:"username" binding:"required,min=5"`
}

type ClientCreated struct {
	Name  string `json:"name" binding:"required,min=1"`
	Email string `json:"email"`
	Phone string `json:"phone"`
}

type ClientUpdated struct {
	Name  string `json:"name" binding:"required,min=1"`
	Email string `json:"email"`
	Phone string `json:"phone"`
}

type ProductCreated struct {
	Name            string  `json:"name" binding:"required,min=1"`
	Description     string  `json:"description"`
	Category        string  `json:"category" binding:"required,oneof=Hair Skin Nail Makeup Others"`
	Brand           string  `json:"brand"`
	StockQuantity   float64 `json:"stock_quantity"`
	MinimumQuantity float64 `json:"minimum_quantity"`
	UnitOfMeasure   string  `json:"unit_of_measure" binding:"omitempty,oneof=unit ml g kg l"`
	UnitCost        float64 `json:"unit_cost" binding:"required"`
	SalePrice       float64 `json:"sale_price"`
	ProfitMargin    float64 `json:"profit_margin"`
	Supplier        string  `json:"supplier"`
	ExpiryDate      string  `json:"expiry_date"`
	Active          bool    `json:"active"`
}

type ProductUpdated struct {
	Name            string  `json:"name" binding:"required,min=1"`
	Description     string  `json:"description"`
	Category        string  `json:"category" binding:"required,oneof=Hair Skin Nail Makeup Others"`
	Brand           string  `json:"brand"`
	StockQuantity   float64 `json:"stock_quantity"`
	MinimumQuantity float64 `json:"minimum_quantity"`
	UnitOfMeasure   string  `json:"unit_of_measure" binding:"omitempty,oneof=unit ml g kg l"`
	UnitCost        float64 `json:"unit_cost" binding:"required"`
	SalePrice       float64 `json:"sale_price"`
	ProfitMargin    float64 `json:"profit_margin"`
	Supplier        string  `json:"supplier"`
	ExpiryDate      string  `json:"expiry_date"`
	Active          bool    `json:"active"`
}

type ServiceCreated struct {
	Name            string  `json:"name" binding:"required,min=1"`
	Description     string  `json:"description"`
	Category        string  `json:"category" binding:"required,oneof=Hair Skin Nail Makeup Other"`
	DurationMinutes int     `json:"duration_minutes" binding:"required,min=1"`
	BasePrice       float64 `json:"base_price" binding:"required"`
	Active          bool    `json:"active"`
}

type ServiceUpdated struct {
	Name            string  `json:"name" binding:"required,min=1"`
	Description     string  `json:"description"`
	Category        string  `json:"category" binding:"required,oneof=Hair Skin Nail Makeup Other"`
	DurationMinutes int     `json:"duration_minutes" binding:"required,min=1"`
	BasePrice       float64 `json:"base_price" binding:"required"`
	Active          bool    `json:"active"`
}

type ServiceProductAdd struct {
	ProductID       int     `json:"product_id" binding:"required"`
	QuantityUsed    float64 `json:"quantity_used" binding:"required"`
	UnitCostAtTime  float64 `json:"unit_cost_at_time"`
	SalePriceAtTime float64 `json:"sale_price_at_time"`
}
