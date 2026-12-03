package validations

type CostCreated struct {
	Description   string  `json:"description" binding:"required,min=1"`
	Category      string  `json:"category" binding:"required,oneof=fixed variable other"`
	Amount        float64 `json:"amount" binding:"required,min=0.01"`
	PaymentMethod string  `json:"payment_method"`
	DueDate       string  `json:"due_date" binding:"required"`
	Recurring     bool    `json:"recurring"`
	Notes         string  `json:"notes"`
}

type CostUpdated struct {
	Description   string  `json:"description" binding:"required,min=1"`
	Category      string  `json:"category" binding:"required,oneof=fixed variable other"`
	Amount        float64 `json:"amount" binding:"required,min=0.01"`
	PaymentMethod string  `json:"payment_method"`
	DueDate       string  `json:"due_date" binding:"required"`
	PaidAt        string  `json:"paid_at"`
	Status        string  `json:"status" binding:"required,oneof=pending paid cancelled"`
	Recurring     bool    `json:"recurring"`
	Notes         string  `json:"notes"`
}
