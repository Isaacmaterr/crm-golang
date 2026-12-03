package repository

import (
	"database/sql"
	"fmt"

	"github.com/Isaacmaterr/crm-golang/internal/models"
)

// execer é satisfeita tanto por *sql.DB quanto por *sql.Tx, permitindo que as
// mesmas queries sejam executadas dentro ou fora de uma transação.
type execer interface {
	Exec(query string, args ...interface{}) (sql.Result, error)
}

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

func (r *ProductRepository) List(page, pageSize int, name string) ([]models.Product, int, error) {
	offset := (page - 1) * pageSize

	query := `SELECT id, name, description, category, brand, stock_quantity, minimum_quantity,
		unit_of_measure, unit_cost, sale_price, profit_margin, supplier,
		COALESCE(expiry_date, '') as expiry_date, active, created_at, updated_at
		FROM products WHERE name LIKE ? ORDER BY id DESC LIMIT ? OFFSET ?`

	like := "%" + name + "%"
	rows, err := r.db.Query(query, like, pageSize, offset)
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
	if err := r.db.QueryRow("SELECT COUNT(*) FROM products WHERE name LIKE ?", like).Scan(&totalRecords); err != nil {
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

// ListLowStock retorna os produtos ativos cujo estoque está no ou abaixo do
// mínimo, ordenados do mais urgente para o menos urgente (menor proporção
// estoque/mínimo primeiro).
func (r *ProductRepository) ListLowStock() ([]models.Product, error) {
	query := `SELECT id, name, description, category, brand, stock_quantity, minimum_quantity,
		unit_of_measure, unit_cost, sale_price, profit_margin, supplier,
		COALESCE(expiry_date, '') as expiry_date, active, created_at, updated_at
		FROM products
		WHERE active = 1 AND minimum_quantity > 0 AND stock_quantity <= minimum_quantity
		ORDER BY (stock_quantity / minimum_quantity) ASC, stock_quantity ASC`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("erro ao listar produtos com estoque baixo: %v", err)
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
			return nil, fmt.Errorf("erro ao ler produto com estoque baixo: %v", err)
		}
		products = append(products, p)
	}
	return products, nil
}

// DecrementStock subtrai a quantidade informada do estoque do produto,
// falhando se o produto não existir ou se o estoque disponível for
// insuficiente (a condição vai na própria query para evitar uma corrida entre
// o SELECT de checagem e o UPDATE).
func (r *ProductRepository) DecrementStock(id int, quantity float64) error {
	return decrementStock(r.db, id, quantity)
}

// DecrementStockTx é equivalente a DecrementStock, mas roda dentro de uma
// transação, para que a baixa de estoque de vários produtos de uma mesma
// venda seja confirmada ou desfeita em conjunto.
func (r *ProductRepository) DecrementStockTx(tx *sql.Tx, id int, quantity float64) error {
	return decrementStock(tx, id, quantity)
}

func decrementStock(ex execer, id int, quantity float64) error {
	result, err := ex.Exec(
		"UPDATE products SET stock_quantity = stock_quantity - ?, updated_at = NOW() WHERE id = ? AND stock_quantity >= ?",
		quantity, id, quantity,
	)
	if err != nil {
		return fmt.Errorf("erro ao baixar estoque do produto: %v", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("erro ao verificar linhas afetadas: %v", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("estoque insuficiente (ou produto com ID %d não encontrado)", id)
	}
	return nil
}

// IncrementStock devolve ao estoque a quantidade informada. Usado quando uma
// venda que já teve o estoque baixado é cancelada ou excluída.
func (r *ProductRepository) IncrementStock(id int, quantity float64) error {
	return incrementStock(r.db, id, quantity)
}

// IncrementStockTx é equivalente a IncrementStock, mas roda dentro de uma
// transação.
func (r *ProductRepository) IncrementStockTx(tx *sql.Tx, id int, quantity float64) error {
	return incrementStock(tx, id, quantity)
}

func incrementStock(ex execer, id int, quantity float64) error {
	result, err := ex.Exec("UPDATE products SET stock_quantity = stock_quantity + ?, updated_at = NOW() WHERE id = ?", quantity, id)
	if err != nil {
		return fmt.Errorf("erro ao devolver estoque do produto: %v", err)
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
