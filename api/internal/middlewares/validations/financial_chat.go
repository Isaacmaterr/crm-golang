package validations

type FinancialChatMessage struct {
	Role    string `json:"role" binding:"required,oneof=user assistant"`
	Content string `json:"content" binding:"required"`
}

type FinancialChatRequest struct {
	Messages []FinancialChatMessage `json:"messages" binding:"required,min=1,dive"`
}
