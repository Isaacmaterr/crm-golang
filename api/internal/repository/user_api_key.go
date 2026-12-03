package repository

import (
	"database/sql"
	"fmt"

	"github.com/Isaacmaterr/crm-golang/internal/models"
)

type UserAPIKeyRepository struct {
	db *sql.DB
}

func NewUserAPIKeyRepository(db *sql.DB) *UserAPIKeyRepository {
	return &UserAPIKeyRepository{db: db}
}

func (r *UserAPIKeyRepository) Upsert(userID int, provider, encryptedKey string) error {
	query := `
		INSERT INTO user_api_keys (user_id, provider, encrypted_key, created_at, updated_at)
		VALUES (?, ?, ?, NOW(), NOW())
		ON DUPLICATE KEY UPDATE encrypted_key = VALUES(encrypted_key), updated_at = NOW()`

	_, err := r.db.Exec(query, userID, provider, encryptedKey)
	if err != nil {
		return fmt.Errorf("erro ao salvar api key: %w", err)
	}
	return nil
}

func (r *UserAPIKeyRepository) GetByUserAndProvider(userID int, provider string) (*models.UserAPIKey, error) {
	query := `SELECT id, user_id, provider, encrypted_key, created_at, updated_at
		FROM user_api_keys WHERE user_id = ? AND provider = ?`

	var k models.UserAPIKey
	err := r.db.QueryRow(query, userID, provider).Scan(
		&k.ID, &k.UserID, &k.Provider, &k.EncryptedKey, &k.CreatedAt, &k.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &k, nil
}
