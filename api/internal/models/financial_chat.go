package models

import "encoding/json"

// ---- Contrato da rota /logado/financial-chat/chat ----

type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ChatToolCall struct {
	Name   string          `json:"name"`
	Input  json.RawMessage `json:"input"`
	Result json.RawMessage `json:"result"`
	Error  string          `json:"error,omitempty"`
}

type FinancialChatResponse struct {
	Reply     string         `json:"reply"`
	ToolCalls []ChatToolCall `json:"tool_calls"`
}

// ---- Resultado da tool get_service_pricing ----

type ServicePricingResult struct {
	ServiceID                 int                     `json:"service_id"`
	ServiceName               string                  `json:"service_name"`
	Category                  string                  `json:"category"`
	DurationMinutes           int                     `json:"duration_minutes"`
	BasePrice                 float64                 `json:"base_price"`
	TotalProductCost          float64                 `json:"total_product_cost"`
	GrossMargin               float64                 `json:"gross_margin"`
	GrossMarginPct            float64                 `json:"gross_margin_pct"`
	OverheadForService        float64                 `json:"overhead_for_service,omitempty"`
	NetProfit                 float64                 `json:"net_profit,omitempty"`
	NetProfitPct              float64                 `json:"net_profit_pct,omitempty"`
	OverheadMonthlyUsed       float64                 `json:"overhead_monthly_used,omitempty"`
	ServiceMinutesSoldMonthly float64                 `json:"service_minutes_sold_this_month,omitempty"`
	OverheadDistortionWarning string                  `json:"overhead_distortion_warning,omitempty"`
	Products                  []ServicePricingProduct `json:"products"`
}

type ServicePricingProduct struct {
	Name           string  `json:"name"`
	QuantityUsed   float64 `json:"quantity_used"`
	UnitCostAtTime float64 `json:"unit_cost_at_time"`
	Cost           float64 `json:"cost"`
}

// ---- Anthropic Messages API (com tool use) ----

type AnthropicTool struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"input_schema"`
}

// AnthropicMessage.Content é string ou []AnthropicContent.
type AnthropicMessage struct {
	Role    string `json:"role"`
	Content any    `json:"content"`
}

type AnthropicRequest struct {
	Model     string             `json:"model"`
	MaxTokens int                `json:"max_tokens"`
	System    string             `json:"system,omitempty"`
	Messages  []AnthropicMessage `json:"messages"`
	Tools     []AnthropicTool    `json:"tools,omitempty"`
}

// AnthropicContent cobre os blocos text, tool_use e tool_result.
type AnthropicContent struct {
	Type string `json:"type"`

	// text
	Text string `json:"text,omitempty"`

	// tool_use
	ID    string          `json:"id,omitempty"`
	Name  string          `json:"name,omitempty"`
	Input json.RawMessage `json:"input,omitempty"`

	// tool_result
	ToolUseID string `json:"tool_use_id,omitempty"`
	Content   string `json:"content,omitempty"`
	IsError   bool   `json:"is_error,omitempty"`
}

type AnthropicResponse struct {
	Content    []AnthropicContent `json:"content"`
	StopReason string             `json:"stop_reason"`
}
