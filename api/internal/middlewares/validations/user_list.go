package validations

type UserList struct {
	Page     int `json:"page" binding:"required,min=1"`
	PageSize int `json:"page_size" binding:"required,min=1"`
}
type UserUpdated struct {
	Nick      string `json:"nick" binding:"required,min=1"`
	Activated int    `json:"activated" binding:"required,min=1"`
}

type UserCreated struct {
	Nick     string `json:"nick" binding:"required,min=5"`
	Password string `json:"password" binding:"required,min=5"`
	Username string `json:"username" binding:"required,min=5"`
}
