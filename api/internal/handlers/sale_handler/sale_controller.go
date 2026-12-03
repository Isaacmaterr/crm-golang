package salehandler

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/Isaacmaterr/crm-golang/internal/middlewares/validations"
	"github.com/Isaacmaterr/crm-golang/internal/models"
	"github.com/Isaacmaterr/crm-golang/internal/repository"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type SaleController struct {
	saleRepo           *repository.SaleRepository
	saleServiceRepo    *repository.SaleServiceRepository
	saleProductRepo    *repository.SaleProductRepository
	productRepo        *repository.ProductRepository
	serviceProductRepo *repository.ServiceProductRepository
	db                 *sql.DB
	logger             *zap.Logger
}

func NewSaleController(
	saleRepo *repository.SaleRepository,
	saleServiceRepo *repository.SaleServiceRepository,
	saleProductRepo *repository.SaleProductRepository,
	productRepo *repository.ProductRepository,
	serviceProductRepo *repository.ServiceProductRepository,
	db *sql.DB,
	logger *zap.Logger,
) *SaleController {
	return &SaleController{
		saleRepo:           saleRepo,
		saleServiceRepo:    saleServiceRepo,
		saleProductRepo:    saleProductRepo,
		productRepo:        productRepo,
		serviceProductRepo: serviceProductRepo,
		db:                 db,
		logger:             logger,
	}
}

// @Summary      Registrar venda/atendimento
// @Tags         sales
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body body validations.SaleCreated true "Dados da venda"
// @Success      200 {object} map[string]interface{}
// @Failure      422 {object} map[string]interface{}
// @Failure      500 {object} map[string]interface{}
// @Router       /logado/sale/created [post]
func (c *SaleController) CreateSale(ctx *gin.Context) {
	var validation validations.SaleCreated
	if err := ctx.ShouldBindJSON(&validation); err != nil {
		ctx.JSON(http.StatusUnprocessableEntity, gin.H{
			"ok":     false,
			"error":  err.Error(),
			"status": "failed",
		})
		return
	}

	if len(validation.Services) == 0 && len(validation.Products) == 0 {
		ctx.JSON(http.StatusUnprocessableEntity, gin.H{
			"ok":     false,
			"error":  "a venda deve conter ao menos um serviço ou produto",
			"status": "failed",
		})
		return
	}

	var sale models.Sale
	sale.ClientID = validation.ClientID
	sale.TotalPrice = validation.TotalPrice
	sale.ScheduledAt = validation.ScheduledAt
	sale.Notes = validation.Notes
	sale.Status = "scheduled"
	sale.PaymentStatus = "pending"

	id, err := c.saleRepo.Insert(sale)
	if err != nil {
		c.logger.Error(err.Error())
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"ok":     false,
			"error":  err.Error(),
			"status": "failed",
		})
		return
	}

	for _, s := range validation.Services {
		if _, err := c.saleServiceRepo.Insert(models.SaleService{
			SaleID:    int(id),
			ServiceID: s.ServiceID,
			Price:     s.Price,
		}); err != nil {
			c.logger.Error(err.Error())
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"ok":     false,
				"error":  "erro ao vincular serviço à venda",
				"status": "failed",
			})
			return
		}
	}

	for _, p := range validation.Products {
		if _, err := c.saleProductRepo.Insert(models.SaleProduct{
			SaleID:    int(id),
			ProductID: p.ProductID,
			Quantity:  p.Quantity,
			Price:     p.Price,
		}); err != nil {
			c.logger.Error(err.Error())
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"ok":     false,
				"error":  "erro ao vincular produto à venda",
				"status": "failed",
			})
			return
		}
	}

	ctx.JSON(http.StatusOK, gin.H{
		"ok":     true,
		"id":     id,
		"status": "success",
	})
}

// @Summary      Listar vendas
// @Tags         sales
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body body validations.UserList true "Paginação"
// @Success      200 {object} map[string]interface{}
// @Router       /logado/sale/list [post]
func (c *SaleController) ListSales(ctx *gin.Context) {
	var validation validations.UserList
	var sales []models.Sale

	ctx.ShouldBindJSON(&validation)

	rows, total, err := c.saleRepo.List(validation.Page, validation.PageSize)
	if err != nil {
		c.logger.Error(err.Error())
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"ok":    false,
			"error": err.Error(),
		})
		return
	}
	defer rows.Close()

	for rows.Next() {
		var sale models.Sale
		if err := rows.Scan(&sale.ID, &sale.ClientID, &sale.Status, &sale.PaymentStatus,
			&sale.TotalPrice, &sale.ScheduledAt, &sale.CompletedAt, &sale.Notes, &sale.CreatedAt, &sale.UpdatedAt,
			&sale.StockDeductedAt); err != nil {
			log.Println(err.Error())
		}
		sales = append(sales, sale)
	}
	rows.Close()

	c.attachItems(sales)

	ctx.JSON(http.StatusOK, gin.H{
		"sales": sales,
		"total": total,
	})
}

// @Summary      Buscar venda por ID
// @Tags         sales
// @Produce      json
// @Security     BearerAuth
// @Param        id path int true "ID da venda"
// @Success      200 {object} map[string]interface{}
// @Failure      404 {object} map[string]interface{}
// @Router       /logado/sale/get/{id} [get]
func (c *SaleController) GetSale(ctx *gin.Context) {
	idParam := ctx.Param("id")
	id, _ := strconv.Atoi(idParam)

	var sale models.Sale
	err := c.saleRepo.GetByID(id).Scan(&sale.ID, &sale.ClientID, &sale.Status, &sale.PaymentStatus,
		&sale.TotalPrice, &sale.ScheduledAt, &sale.CompletedAt, &sale.Notes, &sale.CreatedAt, &sale.UpdatedAt,
		&sale.StockDeductedAt)
	if err != nil {
		c.logger.Error(err.Error())
		ctx.JSON(http.StatusNotFound, gin.H{
			"ok":    false,
			"error": "venda não encontrada",
		})
		return
	}

	services, err := c.saleServiceRepo.ListBySaleID(id)
	if err != nil {
		c.logger.Error(err.Error())
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"ok":    false,
			"error": "erro ao buscar serviços da venda",
		})
		return
	}
	sale.Services = services

	products, err := c.saleProductRepo.ListBySaleID(id)
	if err != nil {
		c.logger.Error(err.Error())
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"ok":    false,
			"error": "erro ao buscar produtos da venda",
		})
		return
	}
	sale.Products = products

	ctx.JSON(http.StatusOK, gin.H{
		"sale": sale,
	})
}

// @Summary      Atualizar venda
// @Tags         sales
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path int true "ID da venda"
// @Param        body body validations.SaleUpdated true "Dados para atualização"
// @Success      200 {object} map[string]interface{}
// @Failure      422 {object} map[string]interface{}
// @Failure      500 {object} map[string]interface{}
// @Router       /logado/sale/updated/{id} [post]
func (c *SaleController) UpdateSale(ctx *gin.Context) {
	idParam := ctx.Param("id")
	id, _ := strconv.Atoi(idParam)

	var validation validations.SaleUpdated
	if err := ctx.ShouldBindJSON(&validation); err != nil {
		ctx.JSON(http.StatusUnprocessableEntity, gin.H{
			"ok":     false,
			"error":  err.Error(),
			"status": "failed",
		})
		return
	}

	tx, err := c.db.Begin()
	if err != nil {
		c.logger.Error(err.Error())
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"ok":    false,
			"error": err.Error(),
		})
		return
	}
	defer tx.Rollback()

	// Trava a linha da venda (FOR UPDATE) para que duas requisições concorrentes
	// não completem a mesma venda e dupliquem a baixa de estoque.
	var currentSale models.Sale
	if err := c.saleRepo.GetByIDForUpdate(tx, id).Scan(&currentSale.ID, &currentSale.ClientID, &currentSale.Status, &currentSale.PaymentStatus,
		&currentSale.TotalPrice, &currentSale.ScheduledAt, &currentSale.CompletedAt, &currentSale.Notes, &currentSale.CreatedAt, &currentSale.UpdatedAt,
		&currentSale.StockDeductedAt); err != nil {
		c.logger.Error(err.Error())
		ctx.JSON(http.StatusNotFound, gin.H{
			"ok":    false,
			"error": "venda não encontrada",
		})
		return
	}

	var sale models.Sale
	sale.Status = validation.Status
	sale.PaymentStatus = validation.PaymentStatus
	sale.TotalPrice = validation.TotalPrice
	sale.CompletedAt = validation.CompletedAt
	sale.Notes = validation.Notes

	if err := c.saleRepo.UpdateTx(tx, id, sale); err != nil {
		c.logger.Error(err.Error())
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"ok":    false,
			"error": err.Error(),
		})
		return
	}

	wasStockDeducted := currentSale.StockDeductedAt != ""
	nowCompleted := sale.Status == "completed"

	// A baixa de estoque só é feita na transição para completed, e só se ainda
	// não tiver sido feita — stockDeductedAt é a flag que impede baixar (ou
	// devolver) o estoque mais de uma vez em alternâncias de status como
	// completed -> cancelled -> completed.
	if nowCompleted && !wasStockDeducted {
		if err := c.deductProductsStock(tx, id); err != nil {
			c.logger.Error(err.Error())
			ctx.JSON(http.StatusUnprocessableEntity, gin.H{
				"ok":    false,
				"error": "não foi possível baixar o estoque: " + err.Error(),
			})
			return
		}
		if err := c.saleRepo.SetStockDeducted(tx, id, true); err != nil {
			c.logger.Error(err.Error())
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"ok":    false,
				"error": err.Error(),
			})
			return
		}
	} else if !nowCompleted && wasStockDeducted {
		// Saindo de completed (ex: cancelada) com estoque já baixado: devolve.
		if err := c.restoreProductsStock(tx, id); err != nil {
			c.logger.Error(err.Error())
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"ok":    false,
				"error": "não foi possível devolver o estoque: " + err.Error(),
			})
			return
		}
		if err := c.saleRepo.SetStockDeducted(tx, id, false); err != nil {
			c.logger.Error(err.Error())
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"ok":    false,
				"error": err.Error(),
			})
			return
		}
	}

	if err := tx.Commit(); err != nil {
		c.logger.Error(err.Error())
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"ok":    false,
			"error": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"ok":     true,
		"status": "success",
	})
}

// deductProductsStock subtrai do estoque a quantidade de cada produto vendido
// diretamente na venda, e também a quantidade de cada produto consumido pela
// receita (service_products) de cada serviço registrado na venda.
func (c *SaleController) deductProductsStock(tx *sql.Tx, saleID int) error {
	products, err := c.saleProductRepo.ListBySaleID(saleID)
	if err != nil {
		return err
	}

	for _, p := range products {
		if err := c.productRepo.DecrementStockTx(tx, p.ProductID, p.Quantity); err != nil {
			return fmt.Errorf("produto %q: %v", p.Name, err)
		}
	}

	servicesUsed, err := c.serviceProductsUsedBySale(saleID)
	if err != nil {
		return err
	}
	for _, sp := range servicesUsed {
		if err := c.productRepo.DecrementStockTx(tx, sp.ProductID, sp.QuantityUsed); err != nil {
			return fmt.Errorf("produto %q (usado no serviço): %v", sp.Name, err)
		}
	}
	return nil
}

// restoreProductsStock devolve ao estoque a quantidade de cada produto vinculado à
// venda (vendidos diretamente e consumidos pelos serviços). Usado quando uma
// venda com estoque já baixado deixa de estar completed (ex: é cancelada) ou
// é excluída.
func (c *SaleController) restoreProductsStock(tx *sql.Tx, saleID int) error {
	products, err := c.saleProductRepo.ListBySaleID(saleID)
	if err != nil {
		return err
	}

	for _, p := range products {
		if err := c.productRepo.IncrementStockTx(tx, p.ProductID, p.Quantity); err != nil {
			return fmt.Errorf("produto %q: %v", p.Name, err)
		}
	}

	servicesUsed, err := c.serviceProductsUsedBySale(saleID)
	if err != nil {
		return err
	}
	for _, sp := range servicesUsed {
		if err := c.productRepo.IncrementStockTx(tx, sp.ProductID, sp.QuantityUsed); err != nil {
			return fmt.Errorf("produto %q (usado no serviço): %v", sp.Name, err)
		}
	}
	return nil
}

// serviceProductsUsedBySale retorna, para cada serviço registrado na venda, os
// produtos da respectiva receita (service_products) com a quantidade usada.
// Um mesmo produto pode aparecer mais de uma vez caso a venda tenha mais de um
// serviço que o utilize, ou o mesmo serviço repetido — cada ocorrência é
// debitada/devolvida separadamente, pois representa um atendimento realizado.
func (c *SaleController) serviceProductsUsedBySale(saleID int) ([]models.ServiceProduct, error) {
	services, err := c.saleServiceRepo.ListBySaleID(saleID)
	if err != nil {
		return nil, err
	}

	var used []models.ServiceProduct
	for _, s := range services {
		recipe, err := c.serviceProductRepo.ListByServiceID(s.ServiceID)
		if err != nil {
			return nil, err
		}
		used = append(used, recipe...)
	}
	return used, nil
}

// @Summary      Deletar venda
// @Tags         sales
// @Produce      json
// @Security     BearerAuth
// @Param        id path int true "ID da venda"
// @Success      200 {object} map[string]interface{}
// @Failure      500 {object} map[string]interface{}
// @Router       /logado/sale/delete/{id} [delete]
func (c *SaleController) DeleteSale(ctx *gin.Context) {
	idParam := ctx.Param("id")
	id, _ := strconv.Atoi(idParam)

	tx, err := c.db.Begin()
	if err != nil {
		c.logger.Error(err.Error())
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"ok":    false,
			"error": err.Error(),
		})
		return
	}
	defer tx.Rollback()

	var currentSale models.Sale
	if err := c.saleRepo.GetByIDForUpdate(tx, id).Scan(&currentSale.ID, &currentSale.ClientID, &currentSale.Status, &currentSale.PaymentStatus,
		&currentSale.TotalPrice, &currentSale.ScheduledAt, &currentSale.CompletedAt, &currentSale.Notes, &currentSale.CreatedAt, &currentSale.UpdatedAt,
		&currentSale.StockDeductedAt); err != nil {
		c.logger.Error(err.Error())
		ctx.JSON(http.StatusNotFound, gin.H{
			"ok":    false,
			"error": "venda não encontrada",
		})
		return
	}

	// Se o estoque já havia sido baixado para essa venda, devolve antes de excluir.
	if currentSale.StockDeductedAt != "" {
		if err := c.restoreProductsStock(tx, id); err != nil {
			c.logger.Error(err.Error())
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"ok":    false,
				"error": "não foi possível devolver o estoque: " + err.Error(),
			})
			return
		}
	}

	if err := c.saleServiceRepo.DeleteBySaleIDTx(tx, id); err != nil {
		c.logger.Error(err.Error())
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"ok":    false,
			"error": err.Error(),
		})
		return
	}

	if err := c.saleProductRepo.DeleteBySaleIDTx(tx, id); err != nil {
		c.logger.Error(err.Error())
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"ok":    false,
			"error": err.Error(),
		})
		return
	}

	if err := c.saleRepo.DeleteTx(tx, id); err != nil {
		c.logger.Error(err.Error())
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"ok":    false,
			"error": err.Error(),
		})
		return
	}

	if err := tx.Commit(); err != nil {
		c.logger.Error(err.Error())
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"ok":    false,
			"error": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"ok":     true,
		"status": "success",
	})
}

// @Summary      Listar vendas por cliente
// @Tags         sales
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        client_id path int true "ID do cliente"
// @Param        body body validations.UserList true "Paginação"
// @Success      200 {object} map[string]interface{}
// @Router       /logado/sale/list-by-client/{client_id} [post]
func (c *SaleController) ListSalesByClient(ctx *gin.Context) {
	clientIDParam := ctx.Param("client_id")
	clientID, _ := strconv.Atoi(clientIDParam)

	var validation validations.UserList
	var sales []models.Sale

	ctx.ShouldBindJSON(&validation)

	rows, total, err := c.saleRepo.ListByClient(clientID, validation.Page, validation.PageSize)
	if err != nil {
		c.logger.Error(err.Error())
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"ok":    false,
			"error": err.Error(),
		})
		return
	}
	defer rows.Close()

	for rows.Next() {
		var sale models.Sale
		if err := rows.Scan(&sale.ID, &sale.ClientID, &sale.Status, &sale.PaymentStatus,
			&sale.TotalPrice, &sale.ScheduledAt, &sale.CompletedAt, &sale.Notes, &sale.CreatedAt, &sale.UpdatedAt,
			&sale.StockDeductedAt); err != nil {
			log.Println(err.Error())
		}
		sales = append(sales, sale)
	}
	rows.Close()

	c.attachItems(sales)

	ctx.JSON(http.StatusOK, gin.H{
		"sales": sales,
		"total": total,
	})
}

// attachItems preenche os serviços e produtos vinculados de cada venda da lista.
func (c *SaleController) attachItems(sales []models.Sale) {
	for i := range sales {
		services, err := c.saleServiceRepo.ListBySaleID(sales[i].ID)
		if err != nil {
			c.logger.Error(err.Error())
		} else {
			sales[i].Services = services
		}

		products, err := c.saleProductRepo.ListBySaleID(sales[i].ID)
		if err != nil {
			c.logger.Error(err.Error())
		} else {
			sales[i].Products = products
		}
	}
}
