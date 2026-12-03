package models

// StockAlert representa um produto cujo estoque está no ou abaixo do mínimo,
// com a quantidade sugerida de reposição para voltar a um nível seguro.
type StockAlert struct {
	ProductID              int     `json:"product_id"`
	Name                   string  `json:"name"`
	Category               string  `json:"category"`
	Supplier               string  `json:"supplier"`
	UnitOfMeasure          string  `json:"unit_of_measure"`
	StockQuantity          float64 `json:"stock_quantity"`
	MinimumQuantity        float64 `json:"minimum_quantity"`
	Deficit                float64 `json:"deficit"`
	SuggestedOrderQuantity float64 `json:"suggested_order_quantity"`
	UrgencyLevel           string  `json:"urgency_level"`
}

type StockAlertResult struct {
	Alerts []StockAlert `json:"alerts"`
	Total  int          `json:"total"`
}
