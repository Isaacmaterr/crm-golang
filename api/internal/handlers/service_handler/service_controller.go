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

type ServiceController struct {
	serviceRepo        *repository.ServiceRepository
	serviceProductRepo *repository.ServiceProductRepository
	logger             *zap.Logger
}

func NewServiceController(serviceRepo *repository.ServiceRepository, serviceProductRepo *repository.ServiceProductRepository, logger *zap.Logger) *ServiceController {
	return &ServiceController{
		serviceRepo:        serviceRepo,
		serviceProductRepo: serviceProductRepo,
		logger:             logger,
	}
}

// @Summary      Criar serviço
// @Tags         services
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body body validations.ServiceCreated true "Dados do serviço"
// @Success      200 {object} map[string]interface{}
// @Failure      422 {object} map[string]interface{}
// @Router       /logado/service/created [post]
func (c *ServiceController) CreateService(ctx *gin.Context) {
	var v validations.ServiceCreated
	if err := ctx.ShouldBindJSON(&v); err != nil {
		ctx.JSON(http.StatusUnprocessableEntity, gin.H{
			"ok":     false,
			"error":  err.Error(),
			"status": "failed",
		})
		return
	}

	service := models.Service{
		Name:            v.Name,
		Description:     v.Description,
		Category:        v.Category,
		DurationMinutes: v.DurationMinutes,
		BasePrice:       v.BasePrice,
		Active:          v.Active,
	}

	id, err := c.serviceRepo.Insert(service)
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

// @Summary      Listar serviços
// @Tags         services
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body body validations.ListByName true "Paginação e filtro opcional por nome"
// @Success      200 {object} map[string]interface{}
// @Router       /logado/service/list [post]
func (c *ServiceController) ListServices(ctx *gin.Context) {
	var v validations.ListByName
	ctx.ShouldBindJSON(&v)

	services, total, err := c.serviceRepo.List(v.Page, v.PageSize, v.Name)
	if err != nil {
		c.logger.Error(err.Error())
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"ok":    false,
			"error": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"services": services,
		"total":    total,
	})
}

// @Summary      Buscar serviço por ID
// @Tags         services
// @Produce      json
// @Security     BearerAuth
// @Param        id path int true "ID do serviço"
// @Success      200 {object} map[string]interface{}
// @Failure      404 {object} map[string]interface{}
// @Router       /logado/service/get/{id} [get]
func (c *ServiceController) GetService(ctx *gin.Context) {
	id, _ := strconv.Atoi(ctx.Param("id"))

	service, err := c.serviceRepo.GetByID(id)
	if err != nil {
		c.logger.Error(err.Error())
		ctx.JSON(http.StatusNotFound, gin.H{
			"ok":    false,
			"error": "serviço não encontrado",
		})
		return
	}

	products, err := c.serviceProductRepo.ListByServiceID(id)
	if err != nil {
		c.logger.Error(err.Error())
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"ok":    false,
			"error": "erro ao buscar produtos do serviço",
		})
		return
	}
	service.Products = products

	ctx.JSON(http.StatusOK, gin.H{"service": service})
}

// @Summary      Atualizar serviço
// @Tags         services
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path int true "ID do serviço"
// @Param        body body validations.ServiceUpdated true "Dados para atualização"
// @Success      200 {object} map[string]interface{}
// @Failure      422 {object} map[string]interface{}
// @Router       /logado/service/updated/{id} [post]
func (c *ServiceController) UpdateService(ctx *gin.Context) {
	id, _ := strconv.Atoi(ctx.Param("id"))

	var v validations.ServiceUpdated
	if err := ctx.ShouldBindJSON(&v); err != nil {
		ctx.JSON(http.StatusUnprocessableEntity, gin.H{
			"ok":     false,
			"error":  err.Error(),
			"status": "failed",
		})
		return
	}

	service := models.Service{
		Name:            v.Name,
		Description:     v.Description,
		Category:        v.Category,
		DurationMinutes: v.DurationMinutes,
		BasePrice:       v.BasePrice,
		Active:          v.Active,
	}

	if err := c.serviceRepo.Update(id, service); err != nil {
		c.logger.Error(err.Error())
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"ok":    false,
			"error": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"ok": true, "status": "success"})
}

// @Summary      Deletar serviço
// @Tags         services
// @Produce      json
// @Security     BearerAuth
// @Param        id path int true "ID do serviço"
// @Success      200 {object} map[string]interface{}
// @Failure      500 {object} map[string]interface{}
// @Router       /logado/service/delete/{id} [delete]
func (c *ServiceController) DeleteService(ctx *gin.Context) {
	id, _ := strconv.Atoi(ctx.Param("id"))

	if err := c.serviceRepo.Delete(id); err != nil {
		c.logger.Error(err.Error())
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"ok":    false,
			"error": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"ok": true, "status": "success"})
}
