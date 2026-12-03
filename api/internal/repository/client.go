package repository

import (
	"database/sql"
	"fmt"

	"github.com/Isaacmaterr/crm-golang/internal/models"
)

type ClientRepository struct {
	db *sql.DB
}

func NewClientRepository(db *sql.DB) *ClientRepository {
	return &ClientRepository{db: db}
}

func (r *ClientRepository) Insert(client models.Client) (int64, error) {
	query := "INSERT INTO `clients` (`name`, `email`, `phone`, `created_at`, `updated_at`) VALUES (?, ?, ?, NOW(), NOW())"
	result, err := r.db.Exec(query, client.Name, client.Email, client.Phone)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *ClientRepository) GetByID(id int) *sql.Row {
	return r.db.QueryRow("SELECT id, name, email, phone, created_at, updated_at FROM `clients` WHERE id = ?", id)
}

func (r *ClientRepository) List(page, pageSize int, name string) (*sql.Rows, int, error) {
	offset := (page - 1) * pageSize

	query := `
        SELECT id, name, email, phone, created_at, updated_at
        FROM clients
        WHERE name LIKE ?
        ORDER BY id DESC
        LIMIT ? OFFSET ?`

	like := "%" + name + "%"
	rows, err := r.db.Query(query, like, pageSize, offset)
	if err != nil {
		return nil, 0, err
	}

	var totalRecords int
	err = r.db.QueryRow("SELECT COUNT(*) FROM clients WHERE name LIKE ?", like).Scan(&totalRecords)
	if err != nil {
		rows.Close()
		return nil, 0, err
	}

	totalPages := (totalRecords + pageSize - 1) / pageSize

	return rows, totalPages, nil
}

func (r *ClientRepository) Update(id int, client models.Client) error {
	query := "UPDATE clients SET name = ?, email = ?, phone = ?, updated_at = NOW() WHERE id = ?"
	result, err := r.db.Exec(query, client.Name, client.Email, client.Phone, id)
	if err != nil {
		return fmt.Errorf("erro ao atualizar cliente: %v", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("erro ao verificar linhas afetadas: %v", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("cliente com ID %d não encontrado", id)
	}

	return nil
}

func (r *ClientRepository) Delete(id int) error {
	result, err := r.db.Exec("DELETE FROM clients WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("erro ao deletar cliente: %v", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("erro ao verificar linhas afetadas: %v", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("cliente com ID %d não encontrado", id)
	}

	return nil
}
