package models

type User struct {
	Username  string `db:"username" json:"username"`
	Password  string `db:"password" json:"password"`
	Nick      string `db:"nick" json:"nick"`
	Activated int    `db:"activated" json:"activated"`
	ID        string `db:"id" json:"id"`
}
