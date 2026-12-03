package clienthandler

import (
	"log"
	"net/http"
	"strconv"

	"github.com/Isaacmaterr/crm-golang/internal/middlewares/validations"
	"github.com/Isaacmaterr/crm-golang/internal/models"
	"github.com/Isaacmaterr/crm-golang/internal/repository"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type ClientController struct {
	clientRepo *repository.ClientRepository
	logger     *zap.Logger
}

func NewClientController(clientRepo *repository.ClientRepository, logger *zap.Logger) *ClientController {
	return &ClientController{
		clientRepo: clientRepo,
		logger:     logger,
	}
}

// @Summary      Criar cliente
// @Tags         clients
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body body validations.ClientCreated true "Dados do cliente"
// @Success      200 {object} map[string]interface{}
// @Failure      422 {object} map[string]interface{}
// @Router       /logado/client/created [post]
func (c *ClientController) CreateClient(ctx *gin.Context) {
	var validation validations.ClientCreated
	if err := ctx.ShouldBindJSON(&validation); err != nil {
		ctx.JSON(http.StatusUnprocessableEntity, gin.H{
			"ok":     false,
			"error":  err.Error(),
			"status": "failed",
		})
		return
	}

	var client models.Client
	client.Name = validation.Name
	client.Email = validation.Email
	client.Phone = validation.Phone

	id, err := c.clientRepo.Insert(client)
	if err != nil {
		c.logger.Error(err.Error())
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"ok":     false,
			"error":  err.Error(),
			"status": "failed",
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"ok":     true,
		"id":     id,
		"status": "success",
	})
}

// @Summary      Listar clientes
// @Tags         clients
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body body validations.ListByName true "Paginação e filtro opcional por nome"
// @Success      200 {object} map[string]interface{}
// @Router       /logado/client/list [post]
func (c *ClientController) ListClients(ctx *gin.Context) {
	var validation validations.ListByName
	var clients []models.Client

	ctx.ShouldBindJSON(&validation)

	rows, total, err := c.clientRepo.List(validation.Page, validation.PageSize, validation.Name)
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
		var client models.Client
		if err := rows.Scan(&client.ID, &client.Name, &client.Email, &client.Phone, &client.CreatedAt, &client.UpdatedAt); err != nil {
			log.Println(err.Error())
		}
		clients = append(clients, client)
	}

	ctx.JSON(http.StatusOK, gin.H{
		"clients": clients,
		"total":   total,
	})
}

// @Summary      Buscar cliente por ID
// @Tags         clients
// @Produce      json
// @Security     BearerAuth
// @Param        id path int true "ID do cliente"
// @Success      200 {object} map[string]interface{}
// @Failure      404 {object} map[string]interface{}
// @Router       /logado/client/get/{id} [get]
func (c *ClientController) GetClient(ctx *gin.Context) {
	idParam := ctx.Param("id")
	id, _ := strconv.Atoi(idParam)

	var client models.Client
	err := c.clientRepo.GetByID(id).Scan(&client.ID, &client.Name, &client.Email, &client.Phone, &client.CreatedAt, &client.UpdatedAt)
	if err != nil {
		c.logger.Error(err.Error())
		ctx.JSON(http.StatusNotFound, gin.H{
			"ok":    false,
			"error": "cliente não encontrado",
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"client": client,
	})
}

// @Summary      Atualizar cliente
// @Tags         clients
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path int true "ID do cliente"
// @Param        body body validations.ClientUpdated true "Dados para atualização"
// @Success      200 {object} map[string]interface{}
// @Failure      422 {object} map[string]interface{}
// @Router       /logado/client/updated/{id} [post]
func (c *ClientController) UpdateClient(ctx *gin.Context) {
	idParam := ctx.Param("id")
	id, _ := strconv.Atoi(idParam)

	var validation validations.ClientUpdated
	if err := ctx.ShouldBindJSON(&validation); err != nil {
		ctx.JSON(http.StatusUnprocessableEntity, gin.H{
			"ok":     false,
			"error":  err.Error(),
			"status": "failed",
		})
		return
	}

	var client models.Client
	client.Name = validation.Name
	client.Email = validation.Email
	client.Phone = validation.Phone

	if err := c.clientRepo.Update(id, client); err != nil {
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

// @Summary      Deletar cliente
// @Tags         clients
// @Produce      json
// @Security     BearerAuth
// @Param        id path int true "ID do cliente"
// @Success      200 {object} map[string]interface{}
// @Failure      500 {object} map[string]interface{}
// @Router       /logado/client/delete/{id} [delete]
func (c *ClientController) DeleteClient(ctx *gin.Context) {
	idParam := ctx.Param("id")
	id, _ := strconv.Atoi(idParam)

	if err := c.clientRepo.Delete(id); err != nil {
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
