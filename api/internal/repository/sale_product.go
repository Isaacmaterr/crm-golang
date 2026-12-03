package repository

import (
	"database/sql"
	"fmt"

	"github.com/Isaacmaterr/crm-golang/internal/models"
)

type SaleProductRepository struct {
	db *sql.DB
}

func NewSaleProductRepository(db *sql.DB) *SaleProductRepository {
	return &SaleProductRepository{db: db}
}

func (r *SaleProductRepository) Insert(sp models.SaleProduct) (int64, error) {
	query := `INSERT INTO sale_products (sale_id, product_id, quantity, price, created_at, updated_at)
		VALUES (?, ?, ?, ?, NOW(), NOW())`

	result, err := r.db.Exec(query, sp.SaleID, sp.ProductID, sp.Quantity, sp.Price)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *SaleProductRepository) ListBySaleID(saleID int) ([]models.SaleProduct, error) {
	query := `
		SELECT sp.id, sp.sale_id, sp.product_id, COALESCE(p.name, '') AS name,
		       sp.quantity, sp.price, sp.created_at, sp.updated_at
		FROM sale_products sp
		LEFT JOIN products p ON p.id = sp.product_id
		WHERE sp.sale_id = ?
		ORDER BY sp.id ASC`

	rows, err := r.db.Query(query, saleID)
	if err != nil {
		return nil, fmt.Errorf("erro ao listar produtos da venda: %v", err)
	}
	defer rows.Close()

	var list []models.SaleProduct
	for rows.Next() {
		var sp models.SaleProduct
		if err := rows.Scan(&sp.ID, &sp.SaleID, &sp.ProductID, &sp.Name, &sp.Quantity, &sp.Price, &sp.CreatedAt, &sp.UpdatedAt); err != nil {
			return nil, fmt.Errorf("erro ao ler produto da venda: %v", err)
		}
		list = append(list, sp)
	}
	if list == nil {
		list = []models.SaleProduct{}
	}
	return list, nil
}

func (r *SaleProductRepository) DeleteBySaleID(saleID int) error {
	return deleteSaleProductsBySaleID(r.db, saleID)
}

// DeleteBySaleIDTx é equivalente a DeleteBySaleID, mas roda dentro de uma
// transação.
func (r *SaleProductRepository) DeleteBySaleIDTx(tx *sql.Tx, saleID int) error {
	return deleteSaleProductsBySaleID(tx, saleID)
}

func deleteSaleProductsBySaleID(ex execer, saleID int) error {
	if _, err := ex.Exec("DELETE FROM sale_products WHERE sale_id = ?", saleID); err != nil {
		return fmt.Errorf("erro ao remover produtos da venda: %v", err)
	}
	return nil
}
