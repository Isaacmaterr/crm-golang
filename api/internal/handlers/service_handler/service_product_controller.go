package servicehandler

import (
	"net/http"
	"strconv"

	"github.com/Isaacmaterr/crm-golang/internal/middlewares/validations"
	"github.com/Isaacmaterr/crm-golang/internal/models"
	"github.com/Isaacmaterr/crm-golang/internal/repository"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type ServiceProductController struct {
	serviceProductRepo *repository.ServiceProductRepository
	logger             *zap.Logger
}

func NewServiceProductController(serviceProductRepo *repository.ServiceProductRepository, logger *zap.Logger) *ServiceProductController {
	return &ServiceProductController{
		serviceProductRepo: serviceProductRepo,
		logger:             logger,
	}
}

// @Summary      Adicionar produto ao serviço
// @Tags         service-products
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        service_id path int true "ID do serviço"
// @Param        body body validations.ServiceProductAdd true "Dados do produto"
// @Success      200 {object} map[string]interface{}
// @Failure      422 {object} map[string]interface{}
// @Router       /logado/service-product/{service_id} [post]
func (c *ServiceProductController) AddProduct(ctx *gin.Context) {
	serviceID, _ := strconv.Atoi(ctx.Param("service_id"))

	var v validations.ServiceProductAdd
	if err := ctx.ShouldBindJSON(&v); err != nil {
		ctx.JSON(http.StatusUnprocessableEntity, gin.H{
			"ok":     false,
			"error":  err.Error(),
			"status": "failed",
		})
		return
	}

	sp := models.ServiceProduct{
		ServiceID:       serviceID,
		ProductID:       v.ProductID,
		QuantityUsed:    v.QuantityUsed,
		UnitCostAtTime:  v.UnitCostAtTime,
		SalePriceAtTime: v.SalePriceAtTime,
	}

	id, err := c.serviceProductRepo.Insert(sp)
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

// @Summary      Remover produto do serviço
// @Tags         service-products
// @Produce      json
// @Security     BearerAuth
// @Param        service_id path int true "ID do serviço"
// @Param        product_id path int true "ID do produto"
// @Success      200 {object} map[string]interface{}
// @Failure      500 {object} map[string]interface{}
// @Router       /logado/service-product/{service_id}/{product_id} [delete]
func (c *ServiceProductController) RemoveProduct(ctx *gin.Context) {
	serviceID, _ := strconv.Atoi(ctx.Param("service_id"))
	productID, _ := strconv.Atoi(ctx.Param("product_id"))

	if err := c.serviceProductRepo.Delete(serviceID, productID); err != nil {
		c.logger.Error(err.Error())
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"ok":    false,
			"error": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"ok": true, "status": "success"})
}
