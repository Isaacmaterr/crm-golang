package repository

import (
	"database/sql"
	"fmt"

	"github.com/Isaacmaterr/crm-golang/internal/models"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{
		db: db,
	}
}

func (userRp *UserRepository) Insert(user models.User) (int64, error) {
	query := "INSERT INTO `users` (`username`, `password`, `nick`,`created_at`,`updated_at`) VALUES ( ?, ? ,?,NOW(),NOW())"
	insertResult, err := userRp.db.Exec(query, user.Username, user.Password, user.Nick)
	if err != nil {
		return 0, err
	}

	return insertResult.LastInsertId()
}

func (userRp *UserRepository) SearchUserByUsername(username string) *sql.Row {
	return userRp.db.QueryRow("select id,username,password,nick from `users` where activated=1 and username = ?", username)
}

func (userRp *UserRepository) SearchUserById(id int) *sql.Row {
	return userRp.db.QueryRow("select id,username,nick,activated from `users` where id = ?", id)
}

func (userRp *UserRepository) UpdateUserNickAndActive(id int, nick string, activated int) error {
	query := `UPDATE users SET nick = ?, activated = ? WHERE id = ?`

	result, err := userRp.db.Exec(query, nick, activated, id)
	if err != nil {
		return fmt.Errorf("erro ao atualizar usuário: %v", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("erro ao verificar linhas afetadas: %v", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("usuário com ID %d não encontrado", id)
	}

	return nil
}

func (userRp *UserRepository) ListUser(page, pageSize int) (*sql.Rows, int, error) {
	// Calcular offset
	offset := (page - 1) * pageSize

	// Query principal com paginação
	query := `
        SELECT id, nick , activated
        FROM users 
        ORDER BY id DESC 
        LIMIT ? OFFSET ?`

	rows, err := userRp.db.Query(query, pageSize, offset)
	if err != nil {
		return nil, 0, err
	}

	// Buscar total de registros para calcular total de páginas
	var totalRecords int
	countQuery := `SELECT COUNT(*) FROM users`
	err = userRp.db.QueryRow(countQuery).Scan(&totalRecords)
	if err != nil {
		rows.Close()
		return nil, 0, err
	}

	totalPages := (totalRecords + pageSize - 1) / pageSize

	return rows, totalPages, nil
}
