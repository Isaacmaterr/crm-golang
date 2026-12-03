package models

type Sale struct {
	ID              int           `db:"id"             json:"id"`
	ClientID        int           `db:"client_id"      json:"client_id"`
	Status          string        `db:"status"         json:"status"`
	PaymentStatus   string        `db:"payment_status" json:"payment_status"`
	TotalPrice      float64       `db:"total_price"    json:"total_price"`
	ScheduledAt     string        `db:"scheduled_at"   json:"scheduled_at"`
	CompletedAt     string        `db:"completed_at"   json:"completed_at"`
	Notes           string        `db:"notes"          json:"notes"`
	CreatedAt       string        `db:"created_at"     json:"created_at"`
	UpdatedAt       string        `db:"updated_at"     json:"updated_at"`
	StockDeductedAt string        `db:"stock_deducted_at" json:"stock_deducted_at"`
	Services        []SaleService `json:"services"`
	Products        []SaleProduct `json:"products"`
}

type SaleStatusBreakdown struct {
	Status     string  `json:"status"`
	Count      int     `json:"count"`
	TotalPrice float64 `json:"total_price"`
}

type SaleAnalysisResult struct {
	StartDate       string                `json:"start_date,omitempty"`
	EndDate         string                `json:"end_date,omitempty"`
	TotalSales      int                   `json:"total_sales"`
	TotalRevenue    float64               `json:"total_revenue"`
	AverageTicket   float64               `json:"average_ticket"`
	PaidRevenue     float64               `json:"paid_revenue"`
	PendingRevenue  float64               `json:"pending_revenue"`
	ByStatus        []SaleStatusBreakdown `json:"by_status"`
	ByPaymentStatus []SaleStatusBreakdown `json:"by_payment_status"`
}
