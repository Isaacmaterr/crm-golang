package validations

type SaveAPIKey struct {
	APIKey string `json:"api_key" binding:"required,min=10"`
}
