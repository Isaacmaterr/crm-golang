package routes

import (
	producthandler "github.com/Isaacmaterr/crm-golang/internal/handlers/product_handler"
	"github.com/Isaacmaterr/crm-golang/internal/middlewares"
	"github.com/gin-gonic/gin"
)

type ProductRoutes struct {
	Gin               *gin.Engine
	AuthMiddleware    *middlewares.AuthMiddleware
	productController *producthandler.ProductController
}

func NewRouteProduct(
	gin *gin.Engine,
	AuthMiddleware *middlewares.AuthMiddleware,
	productController *producthandler.ProductController,
) *ProductRoutes {
	routes := &ProductRoutes{
		Gin:               gin,
		AuthMiddleware:    AuthMiddleware,
		productController: productController,
	}
	routes.InitProductRoutes()
	return routes
}

func (r *ProductRoutes) InitProductRoutes() {
	app := r.Gin
	appLogado := app.Group("/logado")
	appLogado.Use(r.AuthMiddleware.AuthMiddlewareLogin())
	appLogado.POST("/product/created", r.productController.CreateProduct)
	appLogado.POST("/product/list", r.productController.ListProducts)
	appLogado.GET("/product/get/:id", r.productController.GetProduct)
	appLogado.POST("/product/updated/:id", r.productController.UpdateProduct)
	appLogado.DELETE("/product/delete/:id", r.productController.DeleteProduct)
}
