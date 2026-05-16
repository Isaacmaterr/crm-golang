package routes

import (
	servicehandler "github.com/Isaacmaterr/crm-golang/internal/handlers/service_handler"
	"github.com/Isaacmaterr/crm-golang/internal/middlewares"
	"github.com/gin-gonic/gin"
)

type ServiceRoutes struct {
	Gin                      *gin.Engine
	AuthMiddleware           *middlewares.AuthMiddleware
	serviceController        *servicehandler.ServiceController
	serviceProductController *servicehandler.ServiceProductController
}

func NewRouteService(
	gin *gin.Engine,
	AuthMiddleware *middlewares.AuthMiddleware,
	serviceController *servicehandler.ServiceController,
	serviceProductController *servicehandler.ServiceProductController,
) *ServiceRoutes {
	routes := &ServiceRoutes{
		Gin:                      gin,
		AuthMiddleware:           AuthMiddleware,
		serviceController:        serviceController,
		serviceProductController: serviceProductController,
	}
	routes.InitServiceRoutes()
	return routes
}

func (r *ServiceRoutes) InitServiceRoutes() {
	app := r.Gin
	appLogado := app.Group("/logado")
	appLogado.Use(r.AuthMiddleware.AuthMiddlewareLogin())
	appLogado.POST("/service/created", r.serviceController.CreateService)
	appLogado.POST("/service/list", r.serviceController.ListServices)
	appLogado.GET("/service/get/:id", r.serviceController.GetService)
	appLogado.POST("/service/updated/:id", r.serviceController.UpdateService)
	appLogado.DELETE("/service/delete/:id", r.serviceController.DeleteService)
	appLogado.POST("/service-product/:service_id", r.serviceProductController.AddProduct)
	appLogado.DELETE("/service-product/:service_id/:product_id", r.serviceProductController.RemoveProduct)
}
