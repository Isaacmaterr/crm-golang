package routes

import (
	costhandler "github.com/Isaacmaterr/crm-golang/internal/handlers/cost_handler"
	"github.com/Isaacmaterr/crm-golang/internal/middlewares"
	"github.com/gin-gonic/gin"
)

type CostRoutes struct {
	Gin            *gin.Engine
	AuthMiddleware *middlewares.AuthMiddleware
	costController *costhandler.CostController
}

func NewRouteCost(
	gin *gin.Engine,
	AuthMiddleware *middlewares.AuthMiddleware,
	costController *costhandler.CostController,
) *CostRoutes {
	routes := &CostRoutes{
		Gin:            gin,
		AuthMiddleware: AuthMiddleware,
		costController: costController,
	}
	routes.InitCostRoutes()
	return routes
}

func (r *CostRoutes) InitCostRoutes() {
	appLogado := r.Gin.Group("/logado")
	appLogado.Use(r.AuthMiddleware.AuthMiddlewareLogin())
	appLogado.POST("/cost/created", r.costController.CreateCost)
	appLogado.POST("/cost/list", r.costController.ListCosts)
	appLogado.GET("/cost/get/:id", r.costController.GetCost)
	appLogado.POST("/cost/updated/:id", r.costController.UpdateCost)
	appLogado.DELETE("/cost/delete/:id", r.costController.DeleteCost)
}
