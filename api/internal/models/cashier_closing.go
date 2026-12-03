package models

// RecurringCostProjection é uma ocorrência futura de um custo recorrente que
// ainda não tem um lançamento (linha) próprio para o período consultado —
// é uma estimativa, não um custo efetivamente cadastrado nessa janela.
type RecurringCostProjection struct {
	CostID         int     `json:"cost_id"`
	Description    string  `json:"description"`
	Category       string  `json:"category"`
	Amount         float64 `json:"amount"`
	OccurrenceDate string  `json:"occurrence_date"`
}

// CashierClosing é o fechamento de caixa de um período: cruza a receita das
// vendas com os custos lançados na mesma janela de tempo, incluindo uma
// projeção dos custos recorrentes que ainda não têm lançamento no período.
type CashierClosing struct {
	Period    string              `json:"period"`
	StartDate string              `json:"start_date"`
	EndDate   string              `json:"end_date"`
	Sales     *SaleAnalysisResult `json:"sales"`
	Costs     *CostAnalysisResult `json:"costs"` // custos já lançados (linhas reais) no período

	RecurringProjected      []RecurringCostProjection `json:"recurring_projected"`       // ocorrências de custos recorrentes estimadas, sem linha própria no período
	RecurringProjectedTotal float64                   `json:"recurring_projected_total"` // soma de recurring_projected

	TotalCosts      float64 `json:"total_costs"`       // costs.total_amount + recurring_projected_total
	GrossBalance    float64 `json:"gross_balance"`     // total_revenue - total_costs (regime de competência, já com recorrentes projetados)
	NetCashBalance  float64 `json:"net_cash_balance"`  // paid_revenue - costs.paid_amount (caixa efetivamente movimentado; projeções nunca contam como pagas)
	ProfitMarginPct float64 `json:"profit_margin_pct"` // gross_balance / total_revenue * 100 (margem de lucro sobre a receita)
}
