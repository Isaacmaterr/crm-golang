package costhandler

import (
	"net/http"
	"strconv"

	"github.com/Isaacmaterr/crm-golang/internal/middlewares/validations"
	"github.com/Isaacmaterr/crm-golang/internal/models"
	"github.com/Isaacmaterr/crm-golang/internal/repository"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type CostController struct {
	costRepo *repository.CostRepository
	logger   *zap.Logger
}

func NewCostController(costRepo *repository.CostRepository, logger *zap.Logger) *CostController {
	return &CostController{
		costRepo: costRepo,
		logger:   logger,
	}
}

// @Summary      Criar custo
// @Tags         costs
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body body validations.CostCreated true "Dados do custo"
// @Success      200 {object} map[string]interface{}
// @Failure      422 {object} map[string]interface{}
// @Router       /logado/cost/created [post]
func (c *CostController) CreateCost(ctx *gin.Context) {
	var v validations.CostCreated
	if err := ctx.ShouldBindJSON(&v); err != nil {
		ctx.JSON(http.StatusUnprocessableEntity, gin.H{
			"ok":     false,
			"error":  err.Error(),
			"status": "failed",
		})
		return
	}

	cost := models.Cost{
		Description:   v.Description,
		Category:      v.Category,
		Amount:        v.Amount,
		PaymentMethod: v.PaymentMethod,
		DueDate:       v.DueDate,
		Status:        "pending",
		Recurring:     v.Recurring,
		Notes:         v.Notes,
	}

	id, err := c.costRepo.Insert(cost)
	if err != nil {
		c.logger.Error(err.Error())
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"ok":    false,
			"error": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"ok":     true,
		"id":     id,
		"status": "success",
	})
}

// @Summary      Listar custos
// @Tags         costs
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body body validations.ListByName true "Paginação e filtro opcional por descrição"
// @Success      200 {object} map[string]interface{}
// @Router       /logado/cost/list [post]
func (c *CostController) ListCosts(ctx *gin.Context) {
	var v validations.ListByName
	ctx.ShouldBindJSON(&v)

	costs, total, err := c.costRepo.List(v.Page, v.PageSize, v.Name)
	if err != nil {
		c.logger.Error(err.Error())
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"ok":    false,
			"error": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"costs": costs,
		"total": total,
	})
}

// @Summary      Buscar custo por ID
// @Tags         costs
// @Produce      json
// @Security     BearerAuth
// @Param        id path int true "ID do custo"
// @Success      200 {object} map[string]interface{}
// @Failure      404 {object} map[string]interface{}
// @Router       /logado/cost/get/{id} [get]
func (c *CostController) GetCost(ctx *gin.Context) {
	id, _ := strconv.Atoi(ctx.Param("id"))

	cost, err := c.costRepo.GetByID(id)
	if err != nil {
		c.logger.Error(err.Error())
		ctx.JSON(http.StatusNotFound, gin.H{
			"ok":    false,
			"error": "custo não encontrado",
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"cost": cost})
}

// @Summary      Atualizar custo
// @Tags         costs
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path int true "ID do custo"
// @Param        body body validations.CostUpdated true "Dados para atualização"
// @Success      200 {object} map[string]interface{}
// @Failure      422 {object} map[string]interface{}
// @Router       /logado/cost/updated/{id} [post]
func (c *CostController) UpdateCost(ctx *gin.Context) {
	id, _ := strconv.Atoi(ctx.Param("id"))

	var v validations.CostUpdated
	if err := ctx.ShouldBindJSON(&v); err != nil {
		ctx.JSON(http.StatusUnprocessableEntity, gin.H{
			"ok":     false,
			"error":  err.Error(),
			"status": "failed",
		})
		return
	}

	cost := models.Cost{
		Description:   v.Description,
		Category:      v.Category,
		Amount:        v.Amount,
		PaymentMethod: v.PaymentMethod,
		DueDate:       v.DueDate,
		PaidAt:        v.PaidAt,
		Status:        v.Status,
		Recurring:     v.Recurring,
		Notes:         v.Notes,
	}

	if err := c.costRepo.Update(id, cost); err != nil {
		c.logger.Error(err.Error())
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"ok":    false,
			"error": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"ok": true, "status": "success"})
}

// @Summary      Deletar custo
// @Tags         costs
// @Produce      json
// @Security     BearerAuth
// @Param        id path int true "ID do custo"
// @Success      200 {object} map[string]interface{}
// @Failure      500 {object} map[string]interface{}
// @Router       /logado/cost/delete/{id} [delete]
func (c *CostController) DeleteCost(ctx *gin.Context) {
	id, _ := strconv.Atoi(ctx.Param("id"))

	if err := c.costRepo.Delete(id); err != nil {
		c.logger.Error(err.Error())
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"ok":    false,
			"error": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"ok": true, "status": "success"})
}
