package repository

import (
	"database/sql"
	"fmt"

	"github.com/Isaacmaterr/crm-golang/internal/models"
)

type CostRepository struct {
	db *sql.DB
}

func NewCostRepository(db *sql.DB) *CostRepository {
	return &CostRepository{db: db}
}

func (r *CostRepository) Insert(c models.Cost) (int64, error) {
	query := `INSERT INTO costs (description, category, amount, payment_method, due_date, status, recurring, notes, created_at, updated_at)
	          VALUES (?, ?, ?, NULLIF(?, ''), ?, ?, ?, ?, NOW(), NOW())`
	result, err := r.db.Exec(query, c.Description, c.Category, c.Amount, c.PaymentMethod, c.DueDate, c.Status, c.Recurring, c.Notes)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *CostRepository) GetByID(id int) (*models.Cost, error) {
	query := `SELECT id, description, category, amount, COALESCE(payment_method, '') as payment_method,
	                 due_date, COALESCE(paid_at, '') as paid_at, status, recurring,
	                 COALESCE(notes, '') as notes, created_at, updated_at
	          FROM costs WHERE id = ?`

	var c models.Cost
	err := r.db.QueryRow(query, id).Scan(
		&c.ID, &c.Description, &c.Category, &c.Amount, &c.PaymentMethod,
		&c.DueDate, &c.PaidAt, &c.Status, &c.Recurring, &c.Notes, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *CostRepository) List(page, pageSize int, description string) ([]models.Cost, int, error) {
	offset := (page - 1) * pageSize

	query := `SELECT id, description, category, amount, COALESCE(payment_method, '') as payment_method,
	                 due_date, COALESCE(paid_at, '') as paid_at, status, recurring,
	                 COALESCE(notes, '') as notes, created_at, updated_at
	          FROM costs WHERE description LIKE ? ORDER BY due_date DESC LIMIT ? OFFSET ?`

	like := "%" + description + "%"
	rows, err := r.db.Query(query, like, pageSize, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var costs []models.Cost
	for rows.Next() {
		var c models.Cost
		if err := rows.Scan(
			&c.ID, &c.Description, &c.Category, &c.Amount, &c.PaymentMethod,
			&c.DueDate, &c.PaidAt, &c.Status, &c.Recurring, &c.Notes, &c.CreatedAt, &c.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		costs = append(costs, c)
	}

	var totalRecords int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM costs WHERE description LIKE ?", like).Scan(&totalRecords); err != nil {
		return nil, 0, err
	}

	totalPages := (totalRecords + pageSize - 1) / pageSize
	return costs, totalPages, nil
}

func (r *CostRepository) Update(id int, c models.Cost) error {
	query := `UPDATE costs SET description = ?, category = ?, amount = ?, payment_method = NULLIF(?, ''),
	          due_date = ?, paid_at = NULLIF(?, ''), status = ?, recurring = ?, notes = ?, updated_at = NOW()
	          WHERE id = ?`

	result, err := r.db.Exec(query,
		c.Description, c.Category, c.Amount, c.PaymentMethod,
		c.DueDate, c.PaidAt, c.Status, c.Recurring, c.Notes, id,
	)
	if err != nil {
		return fmt.Errorf("erro ao atualizar custo: %v", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("erro ao verificar linhas afetadas: %v", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("custo com ID %d não encontrado", id)
	}
	return nil
}

// ListRecurring retorna todos os custos marcados como recorrentes, para que a
// camada de análise possa projetar as ocorrências futuras que ainda não têm
// um lançamento (linha) próprio no período consultado.
func (r *CostRepository) ListRecurring() ([]models.Cost, error) {
	query := `SELECT id, description, category, amount, COALESCE(payment_method, '') as payment_method,
	                 due_date, COALESCE(paid_at, '') as paid_at, status, recurring,
	                 COALESCE(notes, '') as notes, created_at, updated_at
	          FROM costs WHERE recurring = 1`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("erro ao listar custos recorrentes: %v", err)
	}
	defer rows.Close()

	var costs []models.Cost
	for rows.Next() {
		var c models.Cost
		if err := rows.Scan(
			&c.ID, &c.Description, &c.Category, &c.Amount, &c.PaymentMethod,
			&c.DueDate, &c.PaidAt, &c.Status, &c.Recurring, &c.Notes, &c.CreatedAt, &c.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("erro ao ler custo recorrente: %v", err)
		}
		costs = append(costs, c)
	}
	if costs == nil {
		costs = []models.Cost{}
	}
	return costs, nil
}

// SumNonRecurringByPeriod soma o amount dos custos NÃO recorrentes cujo
// due_date cai em [startDate, endDate] — usado junto com o total de custos
// recorrentes para compor o overhead mensal no rateio de precificação.
func (r *CostRepository) SumNonRecurringByPeriod(startDate, endDate string) (float64, error) {
	query := `SELECT COALESCE(SUM(amount), 0) FROM costs WHERE recurring = 0 AND due_date >= ? AND due_date <= ?`

	var total float64
	if err := r.db.QueryRow(query, startDate, endDate).Scan(&total); err != nil {
		return 0, fmt.Errorf("erro ao somar custos não recorrentes do período: %v", err)
	}
	return total, nil
}

// ListByPeriod retorna, sem paginação, os custos cujo due_date cai dentro de
// [startDate, endDate] — mesmo filtro usado por Analyze, mas devolvendo as
// linhas individuais para quem precisar aplicar regras próprias de negócio
// por custo (em vez do agregado pronto).
func (r *CostRepository) ListByPeriod(startDate, endDate string) ([]models.Cost, error) {
	where := "WHERE 1 = 1"
	args := []interface{}{}
	if startDate != "" {
		where += " AND due_date >= ?"
		args = append(args, startDate)
	}
	if endDate != "" {
		where += " AND due_date <= ?"
		args = append(args, endDate)
	}

	query := `SELECT id, description, category, amount, COALESCE(payment_method, '') as payment_method,
	                 due_date, COALESCE(paid_at, '') as paid_at, status, recurring,
	                 COALESCE(notes, '') as notes, created_at, updated_at
	          FROM costs ` + where

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("erro ao listar custos do período: %v", err)
	}
	defer rows.Close()

	var costs []models.Cost
	for rows.Next() {
		var c models.Cost
		if err := rows.Scan(
			&c.ID, &c.Description, &c.Category, &c.Amount, &c.PaymentMethod,
			&c.DueDate, &c.PaidAt, &c.Status, &c.Recurring, &c.Notes, &c.CreatedAt, &c.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("erro ao ler custo do período: %v", err)
		}
		costs = append(costs, c)
	}
	if costs == nil {
		costs = []models.Cost{}
	}
	return costs, nil
}

// Analyze agrega os custos (opcionalmente filtrados por due_date) em totais
// e quebra por categoria / status.
func (r *CostRepository) Analyze(startDate, endDate string) (*models.CostAnalysisResult, error) {
	where := "WHERE 1 = 1"
	args := []interface{}{}
	if startDate != "" {
		where += " AND due_date >= ?"
		args = append(args, startDate)
	}
	if endDate != "" {
		where += " AND due_date <= ?"
		args = append(args, endDate)
	}

	res := &models.CostAnalysisResult{StartDate: startDate, EndDate: endDate}

	totalsQuery := `SELECT
		COUNT(*),
		COALESCE(SUM(amount), 0),
		COALESCE(SUM(CASE WHEN status = 'paid' THEN amount ELSE 0 END), 0),
		COALESCE(SUM(CASE WHEN status != 'paid' THEN amount ELSE 0 END), 0)
		FROM costs ` + where

	if err := r.db.QueryRow(totalsQuery, args...).Scan(
		&res.TotalCosts, &res.TotalAmount, &res.PaidAmount, &res.PendingAmount,
	); err != nil {
		return nil, fmt.Errorf("erro ao calcular totais de custos: %v", err)
	}

	categoryRows, err := r.db.Query(`SELECT category, COUNT(*), COALESCE(SUM(amount), 0) FROM costs `+where+` GROUP BY category`, args...)
	if err != nil {
		return nil, fmt.Errorf("erro ao agrupar custos por categoria: %v", err)
	}
	defer categoryRows.Close()
	for categoryRows.Next() {
		var b models.CostCategoryBreakdown
		if err := categoryRows.Scan(&b.Category, &b.Count, &b.Amount); err != nil {
			return nil, err
		}
		res.ByCategory = append(res.ByCategory, b)
	}
	categoryRows.Close()

	statusRows, err := r.db.Query(`SELECT status, COUNT(*), COALESCE(SUM(amount), 0) FROM costs `+where+` GROUP BY status`, args...)
	if err != nil {
		return nil, fmt.Errorf("erro ao agrupar custos por status: %v", err)
	}
	defer statusRows.Close()
	for statusRows.Next() {
		var b models.CostStatusBreakdown
		if err := statusRows.Scan(&b.Status, &b.Count, &b.Amount); err != nil {
			return nil, err
		}
		res.ByStatus = append(res.ByStatus, b)
	}

	return res, nil
}

func (r *CostRepository) Delete(id int) error {
	result, err := r.db.Exec("DELETE FROM costs WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("erro ao deletar custo: %v", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("erro ao verificar linhas afetadas: %v", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("custo com ID %d não encontrado", id)
	}
	return nil
}
