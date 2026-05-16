package repository

import (
	"database/sql"
	"fmt"

	"github.com/Isaacmaterr/crm-golang/internal/models"
)

type ProductRepository struct {
	db *sql.DB
}

func NewProductRepository(db *sql.DB) *ProductRepository {
	return &ProductRepository{db: db}
}

func (r *ProductRepository) Insert(p models.Product) (int64, error) {
	query := `INSERT INTO products
		(name, description, category, brand, stock_quantity, minimum_quantity,
		 unit_of_measure, unit_cost, sale_price, profit_margin, supplier, expiry_date, active, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NULLIF(?, ''), ?, NOW(), NOW())`

	result, err := r.db.Exec(query,
		p.Name, p.Description, p.Category, p.Brand,
		p.StockQuantity, p.MinimumQuantity, p.UnitOfMeasure,
		p.UnitCost, p.SalePrice, p.ProfitMargin, p.Supplier,
		p.ExpiryDate, p.Active,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *ProductRepository) GetByID(id int) (*models.Product, error) {
	query := `SELECT id, name, description, category, brand, stock_quantity, minimum_quantity,
		unit_of_measure, unit_cost, sale_price, profit_margin, supplier,
		COALESCE(expiry_date, '') as expiry_date, active, created_at, updated_at
		FROM products WHERE id = ?`

	var p models.Product
	err := r.db.QueryRow(query, id).Scan(
		&p.ID, &p.Name, &p.Description, &p.Category, &p.Brand,
		&p.StockQuantity, &p.MinimumQuantity, &p.UnitOfMeasure,
		&p.UnitCost, &p.SalePrice, &p.ProfitMargin, &p.Supplier,
		&p.ExpiryDate, &p.Active, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *ProductRepository) List(page, pageSize int) ([]models.Product, int, error) {
	offset := (page - 1) * pageSize

	query := `SELECT id, name, description, category, brand, stock_quantity, minimum_quantity,
		unit_of_measure, unit_cost, sale_price, profit_margin, supplier,
		COALESCE(expiry_date, '') as expiry_date, active, created_at, updated_at
		FROM products ORDER BY id DESC LIMIT ? OFFSET ?`

	rows, err := r.db.Query(query, pageSize, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var products []models.Product
	for rows.Next() {
		var p models.Product
		if err := rows.Scan(
			&p.ID, &p.Name, &p.Description, &p.Category, &p.Brand,
			&p.StockQuantity, &p.MinimumQuantity, &p.UnitOfMeasure,
			&p.UnitCost, &p.SalePrice, &p.ProfitMargin, &p.Supplier,
			&p.ExpiryDate, &p.Active, &p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		products = append(products, p)
	}

	var totalRecords int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM products").Scan(&totalRecords); err != nil {
		return nil, 0, err
	}

	totalPages := (totalRecords + pageSize - 1) / pageSize
	return products, totalPages, nil
}

func (r *ProductRepository) Update(id int, p models.Product) error {
	query := `UPDATE products SET
		name = ?, description = ?, category = ?, brand = ?, stock_quantity = ?,
		minimum_quantity = ?, unit_of_measure = ?, unit_cost = ?, sale_price = ?,
		profit_margin = ?, supplier = ?, expiry_date = NULLIF(?, ''), active = ?, updated_at = NOW()
		WHERE id = ?`

	result, err := r.db.Exec(query,
		p.Name, p.Description, p.Category, p.Brand,
		p.StockQuantity, p.MinimumQuantity, p.UnitOfMeasure,
		p.UnitCost, p.SalePrice, p.ProfitMargin, p.Supplier,
		p.ExpiryDate, p.Active, id,
	)
	if err != nil {
		return fmt.Errorf("erro ao atualizar produto: %v", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("erro ao verificar linhas afetadas: %v", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("produto com ID %d não encontrado", id)
	}
	return nil
}

func (r *ProductRepository) Delete(id int) error {
	result, err := r.db.Exec("DELETE FROM products WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("erro ao deletar produto: %v", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("erro ao verificar linhas afetadas: %v", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("produto com ID %d não encontrado", id)
	}
	return nil
}
