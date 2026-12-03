package repository

import (
	"database/sql"
	"fmt"

	"github.com/Isaacmaterr/crm-golang/internal/models"
)

type SaleRepository struct {
	db *sql.DB
}

func NewSaleRepository(db *sql.DB) *SaleRepository {
	return &SaleRepository{db: db}
}

func (r *SaleRepository) Insert(sale models.Sale) (int64, error) {
	query := `INSERT INTO sales (client_id, status, payment_status, total_price, scheduled_at, notes, created_at, updated_at)
	          VALUES (?, ?, ?, ?, ?, NULLIF(?, ''), NOW(), NOW())`
	result, err := r.db.Exec(query, sale.ClientID, sale.Status, sale.PaymentStatus, sale.TotalPrice, sale.ScheduledAt, sale.Notes)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *SaleRepository) GetByID(id int) *sql.Row {
	query := `SELECT id, client_id, status, payment_status, total_price,
	                 scheduled_at, COALESCE(completed_at, '') as completed_at,
	                 COALESCE(notes, '') as notes, created_at, updated_at,
	                 COALESCE(stock_deducted_at, '') as stock_deducted_at
	          FROM sales WHERE id = ?`
	return r.db.QueryRow(query, id)
}

// GetByIDForUpdate busca a venda dentro de uma transação, travando a linha
// (FOR UPDATE) até o commit/rollback. Usado antes de alterar o status da
// venda para evitar que duas requisições concorrentes completem a mesma
// venda e dupliquem a baixa de estoque.
func (r *SaleRepository) GetByIDForUpdate(tx *sql.Tx, id int) *sql.Row {
	query := `SELECT id, client_id, status, payment_status, total_price,
	                 scheduled_at, COALESCE(completed_at, '') as completed_at,
	                 COALESCE(notes, '') as notes, created_at, updated_at,
	                 COALESCE(stock_deducted_at, '') as stock_deducted_at
	          FROM sales WHERE id = ? FOR UPDATE`
	return tx.QueryRow(query, id)
}

func (r *SaleRepository) List(page, pageSize int) (*sql.Rows, int, error) {
	offset := (page - 1) * pageSize

	query := `SELECT id, client_id, status, payment_status, total_price,
	                 scheduled_at, COALESCE(completed_at, '') as completed_at,
	                 COALESCE(notes, '') as notes, created_at, updated_at,
	                 COALESCE(stock_deducted_at, '') as stock_deducted_at
	          FROM sales ORDER BY scheduled_at DESC LIMIT ? OFFSET ?`

	rows, err := r.db.Query(query, pageSize, offset)
	if err != nil {
		return nil, 0, err
	}

	var totalRecords int
	err = r.db.QueryRow("SELECT COUNT(*) FROM sales").Scan(&totalRecords)
	if err != nil {
		rows.Close()
		return nil, 0, err
	}

	totalPages := (totalRecords + pageSize - 1) / pageSize
	return rows, totalPages, nil
}

func (r *SaleRepository) ListByClient(clientID, page, pageSize int) (*sql.Rows, int, error) {
	offset := (page - 1) * pageSize

	query := `SELECT id, client_id, status, payment_status, total_price,
	                 scheduled_at, COALESCE(completed_at, '') as completed_at,
	                 COALESCE(notes, '') as notes, created_at, updated_at,
	                 COALESCE(stock_deducted_at, '') as stock_deducted_at
	          FROM sales WHERE client_id = ? ORDER BY scheduled_at DESC LIMIT ? OFFSET ?`

	rows, err := r.db.Query(query, clientID, pageSize, offset)
	if err != nil {
		return nil, 0, err
	}

	var totalRecords int
	err = r.db.QueryRow("SELECT COUNT(*) FROM sales WHERE client_id = ?", clientID).Scan(&totalRecords)
	if err != nil {
		rows.Close()
		return nil, 0, err
	}

	totalPages := (totalRecords + pageSize - 1) / pageSize
	return rows, totalPages, nil
}

func (r *SaleRepository) Update(id int, sale models.Sale) error {
	return updateSale(r.db, id, sale)
}

// UpdateTx é equivalente a Update, mas roda dentro de uma transação, para que
// a alteração do status da venda e a baixa/devolução de estoque associada
// sejam confirmadas ou desfeitas juntas.
func (r *SaleRepository) UpdateTx(tx *sql.Tx, id int, sale models.Sale) error {
	return updateSale(tx, id, sale)
}

func updateSale(ex execer, id int, sale models.Sale) error {
	query := `UPDATE sales SET status = ?, payment_status = ?, total_price = ?,
	          completed_at = NULLIF(?, ''), notes = NULLIF(?, ''), updated_at = NOW()
	          WHERE id = ?`
	result, err := ex.Exec(query, sale.Status, sale.PaymentStatus, sale.TotalPrice, sale.CompletedAt, sale.Notes, id)
	if err != nil {
		return fmt.Errorf("erro ao atualizar venda: %v", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("erro ao verificar linhas afetadas: %v", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("venda com ID %d não encontrada", id)
	}

	return nil
}

// SetStockDeducted marca (deducted=true) ou limpa (deducted=false) o momento
// em que o estoque dos produtos da venda foi baixado. É a flag que impede a
// baixa (ou a devolução) de ser aplicada mais de uma vez para a mesma venda.
func (r *SaleRepository) SetStockDeducted(tx *sql.Tx, id int, deducted bool) error {
	query := "UPDATE sales SET stock_deducted_at = NULL WHERE id = ?"
	if deducted {
		query = "UPDATE sales SET stock_deducted_at = NOW() WHERE id = ?"
	}
	if _, err := tx.Exec(query, id); err != nil {
		return fmt.Errorf("erro ao atualizar baixa de estoque da venda: %v", err)
	}
	return nil
}

// Analyze agrega as vendas (opcionalmente filtradas por scheduled_at) em totais,
// ticket médio e quebra por status / status de pagamento.
func (r *SaleRepository) Analyze(startDate, endDate string) (*models.SaleAnalysisResult, error) {
	where := "WHERE 1 = 1"
	args := []interface{}{}
	if startDate != "" {
		where += " AND scheduled_at >= ?"
		args = append(args, startDate)
	}
	if endDate != "" {
		where += " AND scheduled_at <= ?"
		args = append(args, endDate)
	}

	res := &models.SaleAnalysisResult{StartDate: startDate, EndDate: endDate}

	totalsQuery := `SELECT
		COUNT(*),
		COALESCE(SUM(total_price), 0),
		COALESCE(AVG(total_price), 0),
		COALESCE(SUM(CASE WHEN payment_status = 'paid' THEN total_price ELSE 0 END), 0),
		COALESCE(SUM(CASE WHEN payment_status != 'paid' THEN total_price ELSE 0 END), 0)
		FROM sales ` + where

	if err := r.db.QueryRow(totalsQuery, args...).Scan(
		&res.TotalSales, &res.TotalRevenue, &res.AverageTicket, &res.PaidRevenue, &res.PendingRevenue,
	); err != nil {
		return nil, fmt.Errorf("erro ao calcular totais de vendas: %v", err)
	}

	statusRows, err := r.db.Query(`SELECT status, COUNT(*), COALESCE(SUM(total_price), 0) FROM sales `+where+` GROUP BY status`, args...)
	if err != nil {
		return nil, fmt.Errorf("erro ao agrupar vendas por status: %v", err)
	}
	defer statusRows.Close()
	for statusRows.Next() {
		var b models.SaleStatusBreakdown
		if err := statusRows.Scan(&b.Status, &b.Count, &b.TotalPrice); err != nil {
			return nil, err
		}
		res.ByStatus = append(res.ByStatus, b)
	}
	statusRows.Close()

	paymentRows, err := r.db.Query(`SELECT payment_status, COUNT(*), COALESCE(SUM(total_price), 0) FROM sales `+where+` GROUP BY payment_status`, args...)
	if err != nil {
		return nil, fmt.Errorf("erro ao agrupar vendas por status de pagamento: %v", err)
	}
	defer paymentRows.Close()
	for paymentRows.Next() {
		var b models.SaleStatusBreakdown
		if err := paymentRows.Scan(&b.Status, &b.Count, &b.TotalPrice); err != nil {
			return nil, err
		}
		res.ByPaymentStatus = append(res.ByPaymentStatus, b)
	}

	return res, nil
}

func (r *SaleRepository) Delete(id int) error {
	return deleteSale(r.db, id)
}

// DeleteTx é equivalente a Delete, mas roda dentro de uma transação, para que
// a exclusão da venda e a devolução de estoque associada sejam confirmadas
// ou desfeitas juntas.
func (r *SaleRepository) DeleteTx(tx *sql.Tx, id int) error {
	return deleteSale(tx, id)
}

func deleteSale(ex execer, id int) error {
	result, err := ex.Exec("DELETE FROM sales WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("erro ao deletar venda: %v", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("erro ao verificar linhas afetadas: %v", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("venda com ID %d não encontrada", id)
	}

	return nil
}
