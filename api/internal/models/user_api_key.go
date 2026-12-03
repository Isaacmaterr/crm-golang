package models

type UserAPIKey struct {
	ID           int    `db:"id" json:"id"`
	UserID       int    `db:"user_id" json:"user_id"`
	Provider     string `db:"provider" json:"provider"`
	EncryptedKey string `db:"encrypted_key" json:"-"`
	CreatedAt    string `db:"created_at" json:"created_at"`
	UpdatedAt    string `db:"updated_at" json:"updated_at"`
}
