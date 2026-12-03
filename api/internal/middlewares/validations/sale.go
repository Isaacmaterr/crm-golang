package validations

type SaleServiceInput struct {
	ServiceID int     `json:"service_id" binding:"required,min=1"`
	Price     float64 `json:"price"      binding:"required"`
}

type SaleProductInput struct {
	ProductID int     `json:"product_id" binding:"required,min=1"`
	Quantity  float64 `json:"quantity"   binding:"required"`
	Price     float64 `json:"price"      binding:"required"`
}

type SaleCreated struct {
	ClientID    int                `json:"client_id"    binding:"required,min=1"`
	Services    []SaleServiceInput `json:"services"      binding:"dive"`
	Products    []SaleProductInput `json:"products"      binding:"dive"`
	TotalPrice  float64            `json:"total_price"  binding:"required"`
	ScheduledAt string             `json:"scheduled_at" binding:"required"`
	Notes       string             `json:"notes"`
}

type SaleUpdated struct {
	Status        string  `json:"status"         binding:"required,oneof=scheduled in_progress completed cancelled"`
	PaymentStatus string  `json:"payment_status" binding:"required,oneof=pending paid cancelled"`
	TotalPrice    float64 `json:"total_price"    binding:"required"`
	CompletedAt   string  `json:"completed_at"`
	Notes         string  `json:"notes"`
}
