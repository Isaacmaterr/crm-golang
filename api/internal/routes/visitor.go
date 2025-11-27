package routes

import (
	"net/http"

	userhandler "github.com/Isaacmaterr/crm-golang/internal/handlers/user_handler"

	"github.com/gin-gonic/gin"
)

type RouteVisitor struct {
	UserController *userhandler.UserController
	Gin            *gin.Engine
}

func NewRouteVisitor(userController *userhandler.UserController, gin *gin.Engine) *RouteVisitor {

	routes := &RouteVisitor{
		UserController: userController,
		Gin:            gin,
	}

	routes.InitVisitorRoutes()

	return routes
}

func (routeVisitor *RouteVisitor) InitVisitorRoutes() {
	app := routeVisitor.Gin
	app.GET("", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{
			"message": "pong kong",
		})
	})
	app.POST("/new/user", routeVisitor.UserController.CreateUser)
	app.POST("/login", routeVisitor.UserController.Login)
}
