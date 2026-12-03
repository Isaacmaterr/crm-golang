package repository

import (
	"database/sql"
	"fmt"

	"github.com/Isaacmaterr/crm-golang/internal/models"
)

type SaleServiceRepository struct {
	db *sql.DB
}

func NewSaleServiceRepository(db *sql.DB) *SaleServiceRepository {
	return &SaleServiceRepository{db: db}
}

func (r *SaleServiceRepository) Insert(ss models.SaleService) (int64, error) {
	query := `INSERT INTO sale_services (sale_id, service_id, price, created_at, updated_at)
		VALUES (?, ?, ?, NOW(), NOW())`

	result, err := r.db.Exec(query, ss.SaleID, ss.ServiceID, ss.Price)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *SaleServiceRepository) ListBySaleID(saleID int) ([]models.SaleService, error) {
	query := `
		SELECT ss.id, ss.sale_id, ss.service_id, COALESCE(s.name, '') AS name,
		       ss.price, ss.created_at, ss.updated_at
		FROM sale_services ss
		LEFT JOIN services s ON s.id = ss.service_id
		WHERE ss.sale_id = ?
		ORDER BY ss.id ASC`

	rows, err := r.db.Query(query, saleID)
	if err != nil {
		return nil, fmt.Errorf("erro ao listar serviços da venda: %v", err)
	}
	defer rows.Close()

	var list []models.SaleService
	for rows.Next() {
		var ss models.SaleService
		if err := rows.Scan(&ss.ID, &ss.SaleID, &ss.ServiceID, &ss.Name, &ss.Price, &ss.CreatedAt, &ss.UpdatedAt); err != nil {
			return nil, fmt.Errorf("erro ao ler serviço da venda: %v", err)
		}
		list = append(list, ss)
	}
	if list == nil {
		list = []models.SaleService{}
	}
	return list, nil
}

// SumDurationMinutesByPeriod soma a duração (duration_minutes) dos serviços
// vendidos cuja venda (sales.scheduled_at) cai em [start, end], ignorando
// vendas canceladas. Usado para ratear custos fixos pelo tempo de atendimento
// efetivamente vendido no período, em vez de uma carga horária teórica.
func (r *SaleServiceRepository) SumDurationMinutesByPeriod(start, end string) (float64, error) {
	query := `
		SELECT COALESCE(SUM(s.duration_minutes), 0)
		FROM sale_services ss
		JOIN sales sa ON sa.id = ss.sale_id
		JOIN services s ON s.id = ss.service_id
		WHERE sa.scheduled_at >= ? AND sa.scheduled_at <= ? AND sa.status != 'cancelled'`

	var total float64
	if err := r.db.QueryRow(query, start, end).Scan(&total); err != nil {
		return 0, fmt.Errorf("erro ao somar minutos de serviços vendidos: %v", err)
	}
	return total, nil
}

func (r *SaleServiceRepository) DeleteBySaleID(saleID int) error {
	return deleteSaleServicesBySaleID(r.db, saleID)
}

// DeleteBySaleIDTx é equivalente a DeleteBySaleID, mas roda dentro de uma
// transação.
func (r *SaleServiceRepository) DeleteBySaleIDTx(tx *sql.Tx, saleID int) error {
	return deleteSaleServicesBySaleID(tx, saleID)
}

func deleteSaleServicesBySaleID(ex execer, saleID int) error {
	if _, err := ex.Exec("DELETE FROM sale_services WHERE sale_id = ?", saleID); err != nil {
		return fmt.Errorf("erro ao remover serviços da venda: %v", err)
	}
	return nil
}
