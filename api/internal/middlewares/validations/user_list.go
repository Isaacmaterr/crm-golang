package validations

type UserList struct {
	Page     int `json:"page" binding:"required,min=1"`
	PageSize int `json:"page_size" binding:"required,min=1"`
}
type UserUpdated struct {
	Nick   string `json:"nick" binding:"required,min=1"`
	Active int    `json:"active" binding:"required,min=1"`
}
