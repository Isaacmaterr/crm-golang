package routes

import (
	salehandler "github.com/Isaacmaterr/crm-golang/internal/handlers/sale_handler"
	"github.com/Isaacmaterr/crm-golang/internal/middlewares"
	"github.com/gin-gonic/gin"
)

type SaleRoutes struct {
	Gin            *gin.Engine
	AuthMiddleware *middlewares.AuthMiddleware
	saleController *salehandler.SaleController
}

func NewRouteSale(
	gin *gin.Engine,
	AuthMiddleware *middlewares.AuthMiddleware,
	saleController *salehandler.SaleController,
) *SaleRoutes {
	routes := &SaleRoutes{
		Gin:            gin,
		AuthMiddleware: AuthMiddleware,
		saleController: saleController,
	}
	routes.InitSaleRoutes()
	return routes
}

func (r *SaleRoutes) InitSaleRoutes() {
	appLogado := r.Gin.Group("/logado")
	appLogado.Use(r.AuthMiddleware.AuthMiddlewareLogin())
	appLogado.POST("/sale/created", r.saleController.CreateSale)
	appLogado.POST("/sale/list", r.saleController.ListSales)
	appLogado.GET("/sale/get/:id", r.saleController.GetSale)
	appLogado.POST("/sale/updated/:id", r.saleController.UpdateSale)
	appLogado.DELETE("/sale/delete/:id", r.saleController.DeleteSale)
	appLogado.POST("/sale/list-by-client/:client_id", r.saleController.ListSalesByClient)
}
