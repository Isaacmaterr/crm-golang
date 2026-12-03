package validations

// ListByName é a paginação com filtro opcional por nome (LIKE %name%).
type ListByName struct {
	Page     int    `json:"page" binding:"required,min=1"`
	PageSize int    `json:"page_size" binding:"required,min=1"`
	Name     string `json:"name"`
}
