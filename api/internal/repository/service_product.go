package repository

import (
	"database/sql"
	"fmt"

	"github.com/Isaacmaterr/crm-golang/internal/models"
)

type ServiceProductRepository struct {
	db *sql.DB
}

func NewServiceProductRepository(db *sql.DB) *ServiceProductRepository {
	return &ServiceProductRepository{db: db}
}

func (r *ServiceProductRepository) Insert(sp models.ServiceProduct) (int64, error) {
	query := `INSERT INTO service_products (service_id, product_id, quantity_used, unit_cost_at_time, sale_price_at_time, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, NOW(), NOW())`

	result, err := r.db.Exec(query, sp.ServiceID, sp.ProductID, sp.QuantityUsed, sp.UnitCostAtTime, sp.SalePriceAtTime)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *ServiceProductRepository) Delete(serviceID, productID int) error {
	result, err := r.db.Exec("DELETE FROM service_products WHERE service_id = ? AND product_id = ?", serviceID, productID)
	if err != nil {
		return fmt.Errorf("erro ao remover produto do serviço: %v", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("erro ao verificar linhas afetadas: %v", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("vínculo entre serviço %d e produto %d não encontrado", serviceID, productID)
	}
	return nil
}

func (r *ServiceProductRepository) ListByServiceID(serviceID int) ([]models.ServiceProduct, error) {
	query := `
		SELECT sp.id, sp.service_id, sp.product_id, COALESCE(p.name, '') AS name,
		       sp.quantity_used, sp.unit_cost_at_time, sp.sale_price_at_time,
		       sp.created_at, sp.updated_at
		FROM service_products sp
		LEFT JOIN products p ON p.id = sp.product_id
		WHERE sp.service_id = ?
		ORDER BY sp.id ASC`

	rows, err := r.db.Query(query, serviceID)
	if err != nil {
		return nil, fmt.Errorf("erro ao listar produtos do serviço: %v", err)
	}
	defer rows.Close()

	var list []models.ServiceProduct
	for rows.Next() {
		var sp models.ServiceProduct
		if err := rows.Scan(
			&sp.ID, &sp.ServiceID, &sp.ProductID, &sp.Name,
			&sp.QuantityUsed, &sp.UnitCostAtTime, &sp.SalePriceAtTime,
			&sp.CreatedAt, &sp.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("erro ao ler produto do serviço: %v", err)
		}
		list = append(list, sp)
	}
	if list == nil {
		list = []models.ServiceProduct{}
	}
	return list, nil
}
