package models

type User struct {
	Username string `db:"username" json:"username"`
	Password string `db:"password" json:"password"`
	Nick     string `db:"nick" json:"nick"`
	ID       string `db:"id" json:"id"`
}
