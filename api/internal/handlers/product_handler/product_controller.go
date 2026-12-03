package producthandler

import (
	"net/http"
	"strconv"

	"github.com/Isaacmaterr/crm-golang/internal/middlewares/validations"
	"github.com/Isaacmaterr/crm-golang/internal/models"
	"github.com/Isaacmaterr/crm-golang/internal/repository"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type ProductController struct {
	productRepo *repository.ProductRepository
	logger      *zap.Logger
}

func NewProductController(productRepo *repository.ProductRepository, logger *zap.Logger) *ProductController {
	return &ProductController{
		productRepo: productRepo,
		logger:      logger,
	}
}

func validationToProduct(v validations.ProductCreated) models.Product {
	return models.Product{
		Name:            v.Name,
		Description:     v.Description,
		Category:        v.Category,
		Brand:           v.Brand,
		StockQuantity:   v.StockQuantity,
		MinimumQuantity: v.MinimumQuantity,
		UnitOfMeasure:   v.UnitOfMeasure,
		UnitCost:        v.UnitCost,
		SalePrice:       v.SalePrice,
		ProfitMargin:    v.ProfitMargin,
		Supplier:        v.Supplier,
		ExpiryDate:      v.ExpiryDate,
		Active:          v.Active,
	}
}

// @Summary      Criar produto
// @Tags         products
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body body validations.ProductCreated true "Dados do produto"
// @Success      200 {object} map[string]interface{}
// @Failure      422 {object} map[string]interface{}
// @Router       /logado/product/created [post]
func (c *ProductController) CreateProduct(ctx *gin.Context) {
	var v validations.ProductCreated
	if err := ctx.ShouldBindJSON(&v); err != nil {
		ctx.JSON(http.StatusUnprocessableEntity, gin.H{
			"ok":     false,
			"error":  err.Error(),
			"status": "failed",
		})
		return
	}

	product := validationToProduct(v)
	id, err := c.productRepo.Insert(product)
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

// @Summary      Listar produtos
// @Tags         products
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body body validations.ListByName true "Paginação e filtro opcional por nome"
// @Success      200 {object} map[string]interface{}
// @Router       /logado/product/list [post]
func (c *ProductController) ListProducts(ctx *gin.Context) {
	var v validations.ListByName
	ctx.ShouldBindJSON(&v)

	products, total, err := c.productRepo.List(v.Page, v.PageSize, v.Name)
	if err != nil {
		c.logger.Error(err.Error())
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"ok":    false,
			"error": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"products": products,
		"total":    total,
	})
}

// @Summary      Buscar produto por ID
// @Tags         products
// @Produce      json
// @Security     BearerAuth
// @Param        id path int true "ID do produto"
// @Success      200 {object} map[string]interface{}
// @Failure      404 {object} map[string]interface{}
// @Router       /logado/product/get/{id} [get]
func (c *ProductController) GetProduct(ctx *gin.Context) {
	id, _ := strconv.Atoi(ctx.Param("id"))

	product, err := c.productRepo.GetByID(id)
	if err != nil {
		c.logger.Error(err.Error())
		ctx.JSON(http.StatusNotFound, gin.H{
			"ok":    false,
			"error": "produto não encontrado",
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"product": product})
}

// @Summary      Atualizar produto
// @Tags         products
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path int true "ID do produto"
// @Param        body body validations.ProductUpdated true "Dados para atualização"
// @Success      200 {object} map[string]interface{}
// @Failure      422 {object} map[string]interface{}
// @Router       /logado/product/updated/{id} [post]
func (c *ProductController) UpdateProduct(ctx *gin.Context) {
	id, _ := strconv.Atoi(ctx.Param("id"))

	var v validations.ProductUpdated
	if err := ctx.ShouldBindJSON(&v); err != nil {
		ctx.JSON(http.StatusUnprocessableEntity, gin.H{
			"ok":     false,
			"error":  err.Error(),
			"status": "failed",
		})
		return
	}

	product := models.Product{
		Name:            v.Name,
		Description:     v.Description,
		Category:        v.Category,
		Brand:           v.Brand,
		StockQuantity:   v.StockQuantity,
		MinimumQuantity: v.MinimumQuantity,
		UnitOfMeasure:   v.UnitOfMeasure,
		UnitCost:        v.UnitCost,
		SalePrice:       v.SalePrice,
		ProfitMargin:    v.ProfitMargin,
		Supplier:        v.Supplier,
		ExpiryDate:      v.ExpiryDate,
		Active:          v.Active,
	}

	if err := c.productRepo.Update(id, product); err != nil {
		c.logger.Error(err.Error())
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"ok":    false,
			"error": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"ok": true, "status": "success"})
}

// @Summary      Deletar produto
// @Tags         products
// @Produce      json
// @Security     BearerAuth
// @Param        id path int true "ID do produto"
// @Success      200 {object} map[string]interface{}
// @Failure      500 {object} map[string]interface{}
// @Router       /logado/product/delete/{id} [delete]
func (c *ProductController) DeleteProduct(ctx *gin.Context) {
	id, _ := strconv.Atoi(ctx.Param("id"))

	if err := c.productRepo.Delete(id); err != nil {
		c.logger.Error(err.Error())
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"ok":    false,
			"error": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"ok": true, "status": "success"})
}
