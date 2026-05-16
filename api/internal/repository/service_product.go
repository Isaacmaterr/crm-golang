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
