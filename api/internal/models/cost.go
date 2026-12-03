package models

type Cost struct {
	ID            int     `db:"id"             json:"id"`
	Description   string  `db:"description"    json:"description"`
	Category      string  `db:"category"       json:"category"`
	Amount        float64 `db:"amount"         json:"amount"`
	PaymentMethod string  `db:"payment_method" json:"payment_method"`
	DueDate       string  `db:"due_date"       json:"due_date"`
	PaidAt        string  `db:"paid_at"        json:"paid_at"`
	Status        string  `db:"status"         json:"status"`
	Recurring     bool    `db:"recurring"      json:"recurring"`
	Notes         string  `db:"notes"          json:"notes"`
	CreatedAt     string  `db:"created_at"     json:"created_at"`
	UpdatedAt     string  `db:"updated_at"     json:"updated_at"`
}

type CostCategoryBreakdown struct {
	Category string  `json:"category"`
	Count    int     `json:"count"`
	Amount   float64 `json:"amount"`
}

type CostStatusBreakdown struct {
	Status string  `json:"status"`
	Count  int     `json:"count"`
	Amount float64 `json:"amount"`
}

// CostAnalysisResult agrega os custos (opcionalmente filtrados por due_date) em totais
// e quebra por categoria / status, no mesmo espírito de SaleAnalysisResult.
type CostAnalysisResult struct {
	StartDate     string                  `json:"start_date,omitempty"`
	EndDate       string                  `json:"end_date,omitempty"`
	TotalCosts    int                     `json:"total_costs"`
	TotalAmount   float64                 `json:"total_amount"`
	PaidAmount    float64                 `json:"paid_amount"`
	PendingAmount float64                 `json:"pending_amount"`
	ByCategory    []CostCategoryBreakdown `json:"by_category"`
	ByStatus      []CostStatusBreakdown   `json:"by_status"`
}
