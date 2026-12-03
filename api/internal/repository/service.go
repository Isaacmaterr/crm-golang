package repository

import (
	"database/sql"
	"fmt"

	"github.com/Isaacmaterr/crm-golang/internal/models"
)

type ServiceRepository struct {
	db *sql.DB
}

func NewServiceRepository(db *sql.DB) *ServiceRepository {
	return &ServiceRepository{db: db}
}

func (r *ServiceRepository) Insert(s models.Service) (int64, error) {
	query := `INSERT INTO services (name, description, category, duration_minutes, base_price, active, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, NOW(), NOW())`

	result, err := r.db.Exec(query, s.Name, s.Description, s.Category, s.DurationMinutes, s.BasePrice, s.Active)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *ServiceRepository) GetByID(id int) (*models.Service, error) {
	query := `SELECT id, name, description, category, duration_minutes, base_price, active, created_at, updated_at
		FROM services WHERE id = ?`

	var s models.Service
	err := r.db.QueryRow(query, id).Scan(
		&s.ID, &s.Name, &s.Description, &s.Category,
		&s.DurationMinutes, &s.BasePrice, &s.Active, &s.CreatedAt, &s.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *ServiceRepository) List(page, pageSize int, name string) ([]models.Service, int, error) {
	offset := (page - 1) * pageSize

	query := `SELECT id, name, description, category, duration_minutes, base_price, active, created_at, updated_at
		FROM services WHERE name LIKE ? ORDER BY id DESC LIMIT ? OFFSET ?`

	like := "%" + name + "%"
	rows, err := r.db.Query(query, like, pageSize, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var services []models.Service
	for rows.Next() {
		var s models.Service
		if err := rows.Scan(
			&s.ID, &s.Name, &s.Description, &s.Category,
			&s.DurationMinutes, &s.BasePrice, &s.Active, &s.CreatedAt, &s.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		services = append(services, s)
	}

	var totalRecords int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM services WHERE name LIKE ?", like).Scan(&totalRecords); err != nil {
		return nil, 0, err
	}

	totalPages := (totalRecords + pageSize - 1) / pageSize
	return services, totalPages, nil
}

func (r *ServiceRepository) Update(id int, s models.Service) error {
	query := `UPDATE services SET name = ?, description = ?, category = ?, duration_minutes = ?,
		base_price = ?, active = ?, updated_at = NOW() WHERE id = ?`

	result, err := r.db.Exec(query, s.Name, s.Description, s.Category, s.DurationMinutes, s.BasePrice, s.Active, id)
	if err != nil {
		return fmt.Errorf("erro ao atualizar serviço: %v", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("erro ao verificar linhas afetadas: %v", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("serviço com ID %d não encontrado", id)
	}
	return nil
}

func (r *ServiceRepository) Delete(id int) error {
	result, err := r.db.Exec("DELETE FROM services WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("erro ao deletar serviço: %v", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("erro ao verificar linhas afetadas: %v", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("serviço com ID %d não encontrado", id)
	}
	return nil
}
