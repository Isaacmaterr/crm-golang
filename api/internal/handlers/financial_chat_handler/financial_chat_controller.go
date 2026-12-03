package financialchathandler

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/Isaacmaterr/crm-golang/internal/config"
	"github.com/Isaacmaterr/crm-golang/internal/helper"
	"github.com/Isaacmaterr/crm-golang/internal/middlewares/validations"
	"github.com/Isaacmaterr/crm-golang/internal/models"
	"github.com/Isaacmaterr/crm-golang/internal/repository"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

const (
	providerAnthropic = "anthropic"
	anthropicModel    = "claude-haiku-4-5-20251001"
	maxToolIterations = 6
)

const systemPromptTemplate = `Você é um consultor financeiro especializado em salões de beleza no Brasil, integrado a um CRM.
Converse em português. Use as ferramentas disponíveis para consultar dados reais do sistema — nunca invente serviços, preços ou custos.
A data de hoje é %s. Use esse valor como referência real para "hoje", "essa semana", "esse mês" etc. — nunca estime, calcule ou invente a data atual a partir de outra fonte.
Ao exibir qualquer data de um resultado de ferramenta (ex.: start_date/end_date de cashier_closing ou analyze_sales), reproduza exatamente a data retornada pela ferramenta, nunca uma data inventada.
Se faltar um parâmetro obrigatório de uma ferramenta (ex.: qual serviço), use list_services para descobrir ou pergunte ao usuário.
Ao analisar a precificação de um serviço, avalie como BOM, ADEQUADO ou BAIXO, explique os pontos principais de forma objetiva e dê recomendações. O rateio do custo fixo (overhead) em get_service_pricing é automático: soma todos os custos recorrentes cadastrados com os custos não recorrentes lançados no mês atual (overhead_monthly_used) e divide pelo total de minutos de serviços vendidos no mês atual, ignorando vendas canceladas (service_minutes_sold_this_month), multiplicando pela duração do serviço avaliado. Se overhead_monthly_used ou service_minutes_sold_this_month vier zerado, não há como ratear (nenhum custo lançado ou nenhuma venda no mês) — explique isso ao usuário em vez de tratar o lucro líquido como zero. Se get_service_pricing retornar overhead_distortion_warning, repasse esse aviso ao usuário (geralmente por amostra pequena no início do mês) e apresente gross_margin/gross_margin_pct (sem overhead) como referência alternativa ao lado do net_profit.
Para perguntas sobre faturamento, desempenho de vendas ou inadimplência, use analyze_sales, opcionalmente filtrando por período.
Para fechamento de caixa (diário, semanal, mensal ou um período customizado), use cashier_closing informando period = "day", "week" ou "month" (relativo a hoje), ou period = "custom" com start_date e end_date.
O resultado de cashier_closing já soma aos custos lançados (costs) uma projeção dos custos recorrentes que ainda não têm lançamento no período (recurring_projected) — total_costs já inclui essa projeção. Ao explicar o fechamento, sempre avise quando houver valores em recurring_projected, citando quais custos são estimativas. Cite profit_margin_pct como a margem de lucro sobre a receita (lucro / receita total × 100).
Um custo recorrente marcado como "paid" cujo pagamento (paid_at) já passou de 30 dias é automaticamente reclassificado como pendente em costs.paid_amount/pending_amount — presume-se que o ciclo seguinte venceu de novo e ainda não foi pago. Se isso mudar o resultado de forma relevante, mencione ao usuário.
Para perguntas sobre estoque, produtos em falta ou o que repor, use check_stock_levels. Ela já retorna apenas os produtos no ou abaixo do mínimo, ordenados do mais urgente para o menos urgente — ao responder, destaque primeiro os de urgency_level "out_of_stock", depois "critical", depois "low", e cite suggested_order_quantity como sugestão de quantidade a comprar.`

var weekdaysPT = map[time.Weekday]string{
	time.Sunday:    "domingo",
	time.Monday:    "segunda-feira",
	time.Tuesday:   "terça-feira",
	time.Wednesday: "quarta-feira",
	time.Thursday:  "quinta-feira",
	time.Friday:    "sexta-feira",
	time.Saturday:  "sábado",
}

func buildSystemPrompt() string {
	now := time.Now()
	return fmt.Sprintf(systemPromptTemplate, now.Format("02/01/2006")+" ("+weekdaysPT[now.Weekday()]+")")
}

type FinancialChatController struct {
	ServiceRepo        *repository.ServiceRepository
	ServiceProductRepo *repository.ServiceProductRepository
	SaleRepo           *repository.SaleRepository
	SaleServiceRepo    *repository.SaleServiceRepository
	CostRepo           *repository.CostRepository
	ProductRepo        *repository.ProductRepository
	UserAPIKeyRepo     *repository.UserAPIKeyRepository
	Config             *config.Config
	logger             *zap.Logger
	httpClient         *http.Client
}

func NewFinancialChatController(
	serviceRepo *repository.ServiceRepository,
	serviceProductRepo *repository.ServiceProductRepository,
	saleRepo *repository.SaleRepository,
	saleServiceRepo *repository.SaleServiceRepository,
	costRepo *repository.CostRepository,
	productRepo *repository.ProductRepository,
	userAPIKeyRepo *repository.UserAPIKeyRepository,
	cfg *config.Config,
	logger *zap.Logger,
) *FinancialChatController {
	return &FinancialChatController{
		ServiceRepo:        serviceRepo,
		ServiceProductRepo: serviceProductRepo,
		SaleRepo:           saleRepo,
		SaleServiceRepo:    saleServiceRepo,
		CostRepo:           costRepo,
		ProductRepo:        productRepo,
		UserAPIKeyRepo:     userAPIKeyRepo,
		Config:             cfg,
		logger:             logger,
		httpClient:         &http.Client{Timeout: 60 * time.Second},
	}
}

// @Summary      Salvar chave da API Anthropic
// @Description  Criptografa e persiste a chave da API Anthropic para o usuário autenticado. Faz upsert — se já existir, substitui.
// @Tags         financial-chat
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body body validations.SaveAPIKey true "Chave da API Anthropic"
// @Success      200 {object} map[string]interface{}
// @Failure      400 {object} map[string]interface{}
// @Failure      500 {object} map[string]interface{}
// @Router       /logado/financial-chat/api-key [post]
func (fc *FinancialChatController) SaveAPIKey(ctx *gin.Context) {
	var body validations.SaveAPIKey
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := fc.userIDFromContext(ctx)

	encKey := helper.DeriveKey(fc.Config.JwtSecret)
	encrypted, err := helper.Encrypt(body.APIKey, encKey)
	if err != nil {
		fc.logger.Error("erro ao criptografar api key", zap.Error(err))
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao salvar chave"})
		return
	}

	if err := fc.UserAPIKeyRepo.Upsert(userID, providerAnthropic, encrypted); err != nil {
		fc.logger.Error("erro ao persistir api key", zap.Error(err))
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao salvar chave"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "chave salva com sucesso"})
}

// @Summary      Chat financeiro com tools
// @Description  Recebe o histórico da conversa. O modelo decide qual tool chamar (list_services, get_service_pricing) e com quais parâmetros; o backend executa a tool, devolve o resultado ao modelo e repete até obter a resposta final. Requer chave da API Anthropic salva previamente.
// @Tags         financial-chat
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body body validations.FinancialChatRequest true "Histórico da conversa"
// @Success      200 {object} models.FinancialChatResponse
// @Failure      400 {object} map[string]interface{}
// @Failure      422 {object} map[string]interface{}
// @Failure      500 {object} map[string]interface{}
// @Router       /logado/financial-chat/chat [post]
func (fc *FinancialChatController) Chat(ctx *gin.Context) {
	var body validations.FinancialChatRequest
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := fc.userIDFromContext(ctx)

	apiKey, err := fc.resolveAPIKey(userID)
	if err != nil {
		fc.logger.Error("chave da Anthropic não encontrada", zap.Int("user_id", userID), zap.Error(err))
		ctx.JSON(http.StatusUnprocessableEntity, gin.H{"error": "chave da API Anthropic não cadastrada para este usuário"})
		return
	}

	messages := make([]models.AnthropicMessage, 0, len(body.Messages))
	for _, m := range body.Messages {
		messages = append(messages, models.AnthropicMessage{Role: m.Role, Content: m.Content})
	}

	toolCalls := []models.ChatToolCall{}

	for i := 0; i < maxToolIterations; i++ {
		resp, err := fc.callAnthropic(apiKey, messages)
		if err != nil {
			fc.logger.Error("erro ao chamar API da Anthropic", zap.Error(err))
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao processar mensagem"})
			return
		}

		if resp.StopReason != "tool_use" {
			ctx.JSON(http.StatusOK, models.FinancialChatResponse{
				Reply:     collectText(resp.Content),
				ToolCalls: toolCalls,
			})
			return
		}

		// Devolve o turno do assistente (com os tool_use) e responde cada um com um tool_result.
		messages = append(messages, models.AnthropicMessage{Role: "assistant", Content: resp.Content})

		results := []models.AnthropicContent{}
		for _, block := range resp.Content {
			if block.Type != "tool_use" {
				continue
			}
			call := models.ChatToolCall{Name: block.Name, Input: block.Input}
			result := models.AnthropicContent{Type: "tool_result", ToolUseID: block.ID}

			out, err := fc.executeTool(block.Name, block.Input)
			if err != nil {
				call.Error = err.Error()
				result.IsError = true
				result.Content = err.Error()
			} else {
				call.Result = out
				result.Content = string(out)
			}
			toolCalls = append(toolCalls, call)
			results = append(results, result)
		}
		messages = append(messages, models.AnthropicMessage{Role: "user", Content: results})
	}

	ctx.JSON(http.StatusInternalServerError, gin.H{"error": "limite de chamadas de tools excedido"})
}

// ---- Tools ----

func toolDefinitions() []models.AnthropicTool {
	return []models.AnthropicTool{
		{
			Name:        "list_services",
			Description: "Lista os serviços cadastrados (id, nome, categoria, duração e preço base). Use para descobrir o service_id a partir do nome citado pelo usuário.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"page":      map[string]any{"type": "integer", "description": "Página (padrão 1)"},
					"page_size": map[string]any{"type": "integer", "description": "Itens por página (padrão 50, máximo 100)"},
				},
			},
		},
		{
			Name:        "get_service_pricing",
			Description: "Calcula os números financeiros de um serviço: custo dos produtos usados, margem bruta e o lucro líquido já rateando automaticamente o custo fixo (custos recorrentes + custos não recorrentes lançados no mês atual) pelo tempo total de serviços vendidos no mês atual.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"service_id": map[string]any{"type": "integer", "description": "ID do serviço"},
				},
				"required": []string{"service_id"},
			},
		},
		{
			Name:        "analyze_sales",
			Description: "Analisa as vendas registradas: total de vendas, receita total, ticket médio, receita paga vs. pendente e a quebra por status e por status de pagamento. Use para responder perguntas sobre desempenho de vendas, faturamento e inadimplência, opcionalmente filtrando por período.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"start_date": map[string]any{"type": "string", "description": "Data inicial (AAAA-MM-DD) para filtrar por scheduled_at (opcional)"},
					"end_date":   map[string]any{"type": "string", "description": "Data final (AAAA-MM-DD) para filtrar por scheduled_at (opcional)"},
				},
			},
		},
		{
			Name:        "check_stock_levels",
			Description: "Verifica o estoque dos produtos e retorna apenas os que estão no ou abaixo da quantidade mínima cadastrada, já ordenados do mais urgente para o menos urgente, com a quantidade sugerida de reposição. Use para responder perguntas sobre estoque baixo, produtos em falta ou o que comprar/repor.",
			InputSchema: map[string]any{
				"type":       "object",
				"properties": map[string]any{},
			},
		},
		{
			Name:        "cashier_closing",
			Description: "Fecha o caixa de um período: cruza a receita das vendas com os custos lançados na mesma janela — incluindo uma projeção dos custos recorrentes (ex.: aluguel) que ainda não têm um lançamento específico nesse período — e retorna saldo bruto, saldo de caixa e margem de lucro (%) sobre a receita. Use period para um intervalo pré-definido relativo a hoje (day/week/month) ou period=\"custom\" com start_date e end_date para um intervalo específico.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"period":     map[string]any{"type": "string", "enum": []string{"day", "week", "month", "custom"}, "description": "'day' = hoje, 'week' = semana atual (segunda a domingo), 'month' = mês atual, 'custom' = usa start_date/end_date. Padrão: 'day'."},
					"start_date": map[string]any{"type": "string", "description": "Data inicial (AAAA-MM-DD). Obrigatório quando period = 'custom'."},
					"end_date":   map[string]any{"type": "string", "description": "Data final (AAAA-MM-DD). Obrigatório quando period = 'custom'."},
				},
			},
		},
	}
}

func (fc *FinancialChatController) executeTool(name string, input json.RawMessage) (json.RawMessage, error) {
	switch name {
	case "list_services":
		var args struct {
			Page     int `json:"page"`
			PageSize int `json:"page_size"`
		}
		if len(input) > 0 {
			if err := json.Unmarshal(input, &args); err != nil {
				return nil, fmt.Errorf("parâmetros inválidos: %w", err)
			}
		}
		if args.Page < 1 {
			args.Page = 1
		}
		if args.PageSize < 1 {
			args.PageSize = 50
		}
		if args.PageSize > 100 {
			args.PageSize = 100
		}
		services, total, err := fc.ServiceRepo.List(args.Page, args.PageSize, "")
		if err != nil {
			fc.logger.Error("tool list_services", zap.Error(err))
			return nil, fmt.Errorf("erro ao listar serviços")
		}
		return json.Marshal(gin.H{"services": services, "total": total})

	case "get_service_pricing":
		var args struct {
			ServiceID int `json:"service_id"`
		}
		if err := json.Unmarshal(input, &args); err != nil {
			return nil, fmt.Errorf("parâmetros inválidos: %w", err)
		}
		if args.ServiceID < 1 {
			return nil, fmt.Errorf("service_id é obrigatório")
		}
		res, err := fc.servicePricing(args.ServiceID)
		if err != nil {
			return nil, err
		}
		return json.Marshal(res)

	case "analyze_sales":
		var args struct {
			StartDate string `json:"start_date"`
			EndDate   string `json:"end_date"`
		}
		if len(input) > 0 {
			if err := json.Unmarshal(input, &args); err != nil {
				return nil, fmt.Errorf("parâmetros inválidos: %w", err)
			}
		}
		res, err := fc.SaleRepo.Analyze(args.StartDate, args.EndDate)
		if err != nil {
			fc.logger.Error("tool analyze_sales", zap.Error(err))
			return nil, fmt.Errorf("erro ao analisar vendas")
		}
		return json.Marshal(res)

	case "check_stock_levels":
		res, err := fc.checkStockLevels()
		if err != nil {
			fc.logger.Error("tool check_stock_levels", zap.Error(err))
			return nil, fmt.Errorf("erro ao verificar estoque")
		}
		return json.Marshal(res)

	case "cashier_closing":
		var args struct {
			Period    string `json:"period"`
			StartDate string `json:"start_date"`
			EndDate   string `json:"end_date"`
		}
		if len(input) > 0 {
			if err := json.Unmarshal(input, &args); err != nil {
				return nil, fmt.Errorf("parâmetros inválidos: %w", err)
			}
		}
		res, err := fc.cashierClosing(args.Period, args.StartDate, args.EndDate)
		if err != nil {
			return nil, err
		}
		return json.Marshal(res)
	}
	return nil, fmt.Errorf("tool desconhecida: %s", name)
}

// resolvePeriod traduz um período pré-definido (day/week/month) em um intervalo
// [start, end] de datetimes relativo a hoje. Para period = "custom" (ou vazio
// quando start/end já vierem preenchidos), usa start/end diretamente.
func resolvePeriod(period, startDate, endDate string) (string, string, error) {
	now := time.Now()

	switch period {
	case "", "day":
		if period == "" && (startDate != "" || endDate != "") {
			return startDate, endDate, nil
		}
		day := now.Format("2006-01-02")
		return day + " 00:00:00", day + " 23:59:59", nil

	case "week":
		offset := (int(now.Weekday()) + 6) % 7 // dias desde a segunda-feira
		monday := now.AddDate(0, 0, -offset)
		sunday := monday.AddDate(0, 0, 6)
		return monday.Format("2006-01-02") + " 00:00:00", sunday.Format("2006-01-02") + " 23:59:59", nil

	case "month":
		firstOfMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
		lastOfMonth := firstOfMonth.AddDate(0, 1, -1)
		return firstOfMonth.Format("2006-01-02") + " 00:00:00", lastOfMonth.Format("2006-01-02") + " 23:59:59", nil

	case "custom":
		if startDate == "" || endDate == "" {
			return "", "", fmt.Errorf("para period = \"custom\" informe start_date e end_date")
		}
		return startDate, endDate, nil
	}

	return "", "", fmt.Errorf("period inválido: %s (use day, week, month ou custom)", period)
}

func (fc *FinancialChatController) cashierClosing(period, startDate, endDate string) (*models.CashierClosing, error) {
	if period == "" {
		period = "day"
	}

	start, end, err := resolvePeriod(period, startDate, endDate)
	if err != nil {
		return nil, err
	}

	sales, err := fc.SaleRepo.Analyze(start, end)
	if err != nil {
		fc.logger.Error("tool cashier_closing: erro ao analisar vendas", zap.Error(err))
		return nil, fmt.Errorf("erro ao analisar vendas do período")
	}

	costs, err := fc.analyzeCostsForClosing(start, end)
	if err != nil {
		fc.logger.Error("tool cashier_closing: erro ao analisar custos", zap.Error(err))
		return nil, fmt.Errorf("erro ao analisar custos do período")
	}

	recurring, err := fc.CostRepo.ListRecurring()
	if err != nil {
		fc.logger.Error("tool cashier_closing: erro ao listar custos recorrentes", zap.Error(err))
		return nil, fmt.Errorf("erro ao projetar custos recorrentes do período")
	}

	projected := []models.RecurringCostProjection{}
	var projectedTotal float64
	startTime, errStart := parseFlexibleDate(start)
	endTime, errEnd := parseFlexibleDate(end)
	if errStart == nil && errEnd == nil {
		projected = projectRecurringCosts(recurring, startTime, endTime)
		for _, p := range projected {
			projectedTotal += p.Amount
		}
	}
	projectedTotal = round2(projectedTotal)

	totalCosts := round2(costs.TotalAmount + projectedTotal)
	grossBalance := round2(sales.TotalRevenue - totalCosts)
	netCashBalance := round2(sales.PaidRevenue - costs.PaidAmount)

	var profitMarginPct float64
	if sales.TotalRevenue > 0 {
		profitMarginPct = round2(grossBalance / sales.TotalRevenue * 100)
	}

	return &models.CashierClosing{
		Period:                  period,
		StartDate:               start,
		EndDate:                 end,
		Sales:                   sales,
		Costs:                   costs,
		RecurringProjected:      projected,
		RecurringProjectedTotal: projectedTotal,
		TotalCosts:              totalCosts,
		GrossBalance:            grossBalance,
		NetCashBalance:          netCashBalance,
		ProfitMarginPct:         profitMarginPct,
	}, nil
}

// stalePaymentDays é o limite usado para considerar o pagamento de um custo
// recorrente "velho demais" para ainda contar como pago no ciclo atual.
const stalePaymentDays = 30

// isStalePaidRecurring indica se um custo recorrente está marcado como pago,
// mas o pagamento (paid_at) já passou de stalePaymentDays — nesse caso o
// ciclo seguinte provavelmente já venceu de novo sem ter sido pago, então o
// agente deve tratá-lo como pendente, não como pago.
func isStalePaidRecurring(c models.Cost, now time.Time) bool {
	if !c.Recurring || c.Status != "paid" || c.PaidAt == "" {
		return false
	}
	paidAt, err := parseFlexibleDate(c.PaidAt)
	if err != nil {
		return false
	}
	return paidAt.Before(now.AddDate(0, 0, -stalePaymentDays))
}

// analyzeCostsForClosing agrega os custos lançados no período como
// CostRepository.Analyze, mas reclassifica como pendente qualquer custo
// recorrente "paid" cujo paid_at tenha mais de stalePaymentDays dias — o
// agente nunca deve contar como pago um ciclo recorrente que provavelmente
// já venceu de novo.
func (fc *FinancialChatController) analyzeCostsForClosing(start, end string) (*models.CostAnalysisResult, error) {
	rows, err := fc.CostRepo.ListByPeriod(start, end)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar custos do período: %w", err)
	}

	now := time.Now()
	res := &models.CostAnalysisResult{StartDate: start, EndDate: end}

	categoryTotals := map[string]*models.CostCategoryBreakdown{}
	statusTotals := map[string]*models.CostStatusBreakdown{}

	for _, c := range rows {
		effectiveStatus := c.Status
		if isStalePaidRecurring(c, now) {
			effectiveStatus = "pending"
		}

		res.TotalCosts++
		res.TotalAmount += c.Amount
		if effectiveStatus == "paid" {
			res.PaidAmount += c.Amount
		} else {
			res.PendingAmount += c.Amount
		}

		cat, ok := categoryTotals[c.Category]
		if !ok {
			cat = &models.CostCategoryBreakdown{Category: c.Category}
			categoryTotals[c.Category] = cat
		}
		cat.Count++
		cat.Amount += c.Amount

		st, ok := statusTotals[effectiveStatus]
		if !ok {
			st = &models.CostStatusBreakdown{Status: effectiveStatus}
			statusTotals[effectiveStatus] = st
		}
		st.Count++
		st.Amount += c.Amount
	}

	for _, cat := range categoryTotals {
		cat.Amount = round2(cat.Amount)
		res.ByCategory = append(res.ByCategory, *cat)
	}
	for _, st := range statusTotals {
		st.Amount = round2(st.Amount)
		res.ByStatus = append(res.ByStatus, *st)
	}
	res.TotalAmount = round2(res.TotalAmount)
	res.PaidAmount = round2(res.PaidAmount)
	res.PendingAmount = round2(res.PendingAmount)

	return res, nil
}

// parseFlexibleDate aceita tanto "AAAA-MM-DD HH:MM:SS" (gerado por resolvePeriod)
// quanto "AAAA-MM-DD" (due_date de costs, ou datas customizadas do usuário).
func parseFlexibleDate(s string) (time.Time, error) {
	for _, layout := range []string{"2006-01-02 15:04:05", "2006-01-02"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("data inválida: %s", s)
}

// projectRecurringCosts estima, para cada custo recorrente, as ocorrências
// mensais (mesmo dia do due_date original) que caem dentro de [start, end] e
// ainda não têm uma linha própria — ou seja, todo mês a partir do mês do
// due_date original, exceto o próprio mês de origem (que já é uma linha real,
// contada por CostRepository.Analyze). Não projeta para trás do due_date original.
func projectRecurringCosts(recurring []models.Cost, start, end time.Time) []models.RecurringCostProjection {
	projections := []models.RecurringCostProjection{}

	for _, c := range recurring {
		due, err := parseFlexibleDate(c.DueDate)
		if err != nil {
			continue
		}

		cursorYear, cursorMonth := due.Year(), int(due.Month())
		for {
			cursorMonth++
			if cursorMonth > 12 {
				cursorMonth = 1
				cursorYear++
			}
			firstOfCursorMonth := time.Date(cursorYear, time.Month(cursorMonth), 1, 0, 0, 0, 0, due.Location())
			if firstOfCursorMonth.After(end) {
				break
			}

			occurrence := clampToMonth(cursorYear, time.Month(cursorMonth), due.Day(), due.Location())
			if !occurrence.Before(start) && !occurrence.After(end) {
				projections = append(projections, models.RecurringCostProjection{
					CostID:         c.ID,
					Description:    c.Description,
					Category:       c.Category,
					Amount:         c.Amount,
					OccurrenceDate: occurrence.Format("2006-01-02"),
				})
			}
		}
	}

	return projections
}

// clampToMonth monta a data year-month-day, ajustando day para o último dia
// válido do mês quando o mês de destino for mais curto (ex.: due_date 31 em
// fevereiro vira 28/29).
func clampToMonth(year int, month time.Month, day int, loc *time.Location) time.Time {
	firstOfNextMonth := time.Date(year, month+1, 1, 0, 0, 0, 0, loc)
	lastDayOfMonth := firstOfNextMonth.AddDate(0, 0, -1).Day()
	if day > lastDayOfMonth {
		day = lastDayOfMonth
	}
	return time.Date(year, month, day, 0, 0, 0, 0, loc)
}

// criticalStockRatio define o limite de estoque/mínimo abaixo do qual um
// produto é considerado "critical" em vez de apenas "low".
const criticalStockRatio = 0.5

// checkStockLevels busca os produtos no ou abaixo do estoque mínimo e monta,
// para cada um, a quantidade sugerida de reposição (o suficiente para voltar
// ao dobro do mínimo) e um nível de urgência, mantendo a ordenação do mais
// urgente para o menos urgente já definida pela query.
func (fc *FinancialChatController) checkStockLevels() (*models.StockAlertResult, error) {
	products, err := fc.ProductRepo.ListLowStock()
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar produtos com estoque baixo: %w", err)
	}

	alerts := make([]models.StockAlert, 0, len(products))
	for _, p := range products {
		deficit := round2(p.MinimumQuantity - p.StockQuantity)

		suggested := round2((p.MinimumQuantity * 2) - p.StockQuantity)
		if suggested < 0 {
			suggested = 0
		}

		urgency := "low"
		switch {
		case p.StockQuantity <= 0:
			urgency = "out_of_stock"
		case p.StockQuantity/p.MinimumQuantity <= criticalStockRatio:
			urgency = "critical"
		}

		alerts = append(alerts, models.StockAlert{
			ProductID:              p.ID,
			Name:                   p.Name,
			Category:               p.Category,
			Supplier:               p.Supplier,
			UnitOfMeasure:          p.UnitOfMeasure,
			StockQuantity:          p.StockQuantity,
			MinimumQuantity:        p.MinimumQuantity,
			Deficit:                deficit,
			SuggestedOrderQuantity: suggested,
			UrgencyLevel:           urgency,
		})
	}

	return &models.StockAlertResult{Alerts: alerts, Total: len(alerts)}, nil
}

// sumMonthlyOverheadCosts soma, como overhead mensal no rateio de
// get_service_pricing: (1) todos os custos marcados como recorrentes (mesma
// fonte já usada na projeção de cashier_closing — seu valor mensal vale
// independente do due_date original) e (2) os custos NÃO recorrentes cujo
// due_date cai dentro de [monthStart, monthEnd] (lançamentos pontuais do mês,
// ex.: uma compra avulsa), para não ignorar gastos do mês que não se repetem.
func (fc *FinancialChatController) sumMonthlyOverheadCosts(monthStart, monthEnd string) (float64, error) {
	recurring, err := fc.CostRepo.ListRecurring()
	if err != nil {
		fc.logger.Error("tool get_service_pricing: erro ao listar custos recorrentes", zap.Error(err))
		return 0, fmt.Errorf("erro ao buscar custos recorrentes")
	}
	var recurringTotal float64
	for _, c := range recurring {
		recurringTotal += c.Amount
	}

	nonRecurringTotal, err := fc.CostRepo.SumNonRecurringByPeriod(monthStart, monthEnd)
	if err != nil {
		fc.logger.Error("tool get_service_pricing: erro ao somar custos não recorrentes do mês", zap.Error(err))
		return 0, fmt.Errorf("erro ao buscar custos não recorrentes do mês")
	}

	return round2(recurringTotal + nonRecurringTotal), nil
}

func (fc *FinancialChatController) servicePricing(serviceID int) (*models.ServicePricingResult, error) {
	service, err := fc.ServiceRepo.GetByID(serviceID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("serviço %d não encontrado", serviceID)
		}
		fc.logger.Error("tool get_service_pricing: erro ao buscar serviço", zap.Error(err))
		return nil, fmt.Errorf("erro ao buscar serviço")
	}

	products, err := fc.ServiceProductRepo.ListByServiceID(serviceID)
	if err != nil {
		fc.logger.Error("tool get_service_pricing: erro ao buscar produtos", zap.Error(err))
		return nil, fmt.Errorf("erro ao buscar produtos do serviço")
	}

	res := &models.ServicePricingResult{
		ServiceID:       service.ID,
		ServiceName:     service.Name,
		Category:        service.Category,
		DurationMinutes: service.DurationMinutes,
		BasePrice:       service.BasePrice,
		Products:        []models.ServicePricingProduct{},
	}

	var totalCost float64
	for _, p := range products {
		cost := p.QuantityUsed * p.UnitCostAtTime
		totalCost += cost
		res.Products = append(res.Products, models.ServicePricingProduct{
			Name:           p.Name,
			QuantityUsed:   p.QuantityUsed,
			UnitCostAtTime: p.UnitCostAtTime,
			Cost:           round2(cost),
		})
	}

	grossMargin := service.BasePrice - totalCost
	res.TotalProductCost = round2(totalCost)
	res.GrossMargin = round2(grossMargin)
	if service.BasePrice > 0 {
		res.GrossMarginPct = round2(grossMargin / service.BasePrice * 100)
	}

	monthStart, monthEnd, err := resolvePeriod("month", "", "")
	if err != nil {
		return nil, err
	}

	overheadMonthly, err := fc.sumMonthlyOverheadCosts(monthStart, monthEnd)
	if err != nil {
		return nil, err
	}

	soldMinutes, err := fc.SaleServiceRepo.SumDurationMinutesByPeriod(monthStart, monthEnd)
	if err != nil {
		fc.logger.Error("tool get_service_pricing: erro ao somar minutos vendidos no mês", zap.Error(err))
		return nil, fmt.Errorf("erro ao ratear custos fixos")
	}
	res.OverheadMonthlyUsed = overheadMonthly
	res.ServiceMinutesSoldMonthly = round2(soldMinutes)

	// Amostra pequena demais pra ratear com confiança: início do mês (poucos dias
	// corridos) ou menos minutos vendidos no mês do que a duração do próprio
	// serviço avaliado — nesses casos o overhead por serviço fica inflado e
	// instável, então avisamos e deixamos a margem bruta (sem overhead) como
	// referência alternativa.
	if overheadMonthly > 0 {
		if soldMinutes <= 0 {
			res.OverheadDistortionWarning = "Ainda não há nenhuma venda de serviço registrada neste mês, então não foi possível ratear o overhead (pode ser início de mês) — use a margem bruta (gross_margin/gross_margin_pct), sem overhead, como referência até haver vendas."
		} else {
			overhead := overheadMonthly / soldMinutes * float64(service.DurationMinutes)
			netProfit := grossMargin - overhead
			res.OverheadForService = round2(overhead)
			res.NetProfit = round2(netProfit)
			if service.BasePrice > 0 {
				res.NetProfitPct = round2(netProfit / service.BasePrice * 100)
			}

			if isLowSample(soldMinutes, service.DurationMinutes) {
				res.OverheadDistortionWarning = "Poucos minutos de serviços vendidos neste mês até agora — comum no início do mês, antes de acumular vendas suficientes — o que pode inflar o overhead atribuído a este serviço. Considere também a margem bruta (gross_margin/gross_margin_pct), sem overhead, como referência."
			}
		}
	}

	return res, nil
}

// lowSampleDayThreshold é o nº de dias corridos do mês até o qual ainda
// consideramos a amostra de minutos vendidos pequena demais para um rateio
// estável, mesmo que soldMinutes já seja > 0.
const lowSampleDayThreshold = 5

// isLowSample sinaliza quando o rateio de overhead está apoiado em pouca
// informação do mês atual: ou estamos nos primeiros dias do mês, ou o total de
// minutos vendidos é menor que a duração do próprio serviço avaliado (ou
// seja, nem um atendimento desse serviço ainda entrou na conta).
func isLowSample(soldMinutes float64, serviceDurationMinutes int) bool {
	return time.Now().Day() <= lowSampleDayThreshold || soldMinutes < float64(serviceDurationMinutes)
}

// ---- Anthropic ----

func (fc *FinancialChatController) callAnthropic(apiKey string, messages []models.AnthropicMessage) (*models.AnthropicResponse, error) {
	payload, err := json.Marshal(models.AnthropicRequest{
		Model:     anthropicModel,
		MaxTokens: 1024,
		System:    buildSystemPrompt(),
		Messages:  messages,
		Tools:     toolDefinitions(),
	})
	if err != nil {
		return nil, fmt.Errorf("erro ao serializar request: %w", err)
	}

	req, err := http.NewRequest("POST", "https://api.anthropic.com/v1/messages", bytes.NewBuffer(payload))
	if err != nil {
		return nil, fmt.Errorf("erro ao criar request: %w", err)
	}
	req.Header.Set("x-api-key", apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")
	req.Header.Set("content-type", "application/json")

	resp, err := fc.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("erro na chamada à Anthropic: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("erro ao ler resposta: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("anthropic retornou status %d: %s", resp.StatusCode, string(body))
	}

	var out models.AnthropicResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("erro ao deserializar resposta: %w", err)
	}
	if len(out.Content) == 0 {
		return nil, fmt.Errorf("resposta da Anthropic sem conteúdo")
	}
	return &out, nil
}

func collectText(blocks []models.AnthropicContent) string {
	var sb strings.Builder
	for _, b := range blocks {
		if b.Type == "text" {
			sb.WriteString(b.Text)
		}
	}
	return sb.String()
}

// ---- helpers ----

func (fc *FinancialChatController) resolveAPIKey(userID int) (string, error) {
	record, err := fc.UserAPIKeyRepo.GetByUserAndProvider(userID, providerAnthropic)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", fmt.Errorf("nenhuma chave cadastrada")
		}
		return "", err
	}
	encKey := helper.DeriveKey(fc.Config.JwtSecret)
	return helper.Decrypt(record.EncryptedKey, encKey)
}

func (fc *FinancialChatController) userIDFromContext(ctx *gin.Context) int {
	raw, _ := ctx.Get("user_id")
	switch v := raw.(type) {
	case float64:
		return int(v)
	case int:
		return v
	case int64:
		return int(v)
	}
	return 0
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}
