package routes

import (
	clienthandler "github.com/Isaacmaterr/crm-golang/internal/handlers/client_handler"
	"github.com/Isaacmaterr/crm-golang/internal/middlewares"
	"github.com/gin-gonic/gin"
)

type ClientRoutes struct {
	Gin              *gin.Engine
	AuthMiddleware   *middlewares.AuthMiddleware
	clientController *clienthandler.ClientController
}

func NewRouteClient(
	gin *gin.Engine,
	AuthMiddleware *middlewares.AuthMiddleware,
	clientController *clienthandler.ClientController,
) *ClientRoutes {
	routes := &ClientRoutes{
		Gin:              gin,
		AuthMiddleware:   AuthMiddleware,
		clientController: clientController,
	}
	routes.InitClientRoutes()
	return routes
}

func (r *ClientRoutes) InitClientRoutes() {
	app := r.Gin
	appLogado := app.Group("/logado")

	appLogado.Use(r.AuthMiddleware.AuthMiddlewareLogin())
	appLogado.POST("/client/created", r.clientController.CreateClient)
	appLogado.POST("/client/list", r.clientController.ListClients)
	appLogado.GET("/client/get/:id", r.clientController.GetClient)
	appLogado.POST("/client/updated/:id", r.clientController.UpdateClient)
	appLogado.DELETE("/client/delete/:id", r.clientController.DeleteClient)
}
