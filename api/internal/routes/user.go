package routes

import (
	userhandler "github.com/Isaacmaterr/crm-golang/internal/handlers/user_handler"
	"github.com/Isaacmaterr/crm-golang/internal/middlewares"
	"github.com/gin-gonic/gin"
)

type UserRoutes struct {
	Gin            *gin.Engine
	AuthMiddleware *middlewares.AuthMiddleware
	userController *userhandler.UserController
}

func NewRouteUser(
	gin *gin.Engine,
	AuthMiddleware *middlewares.AuthMiddleware,
	userController *userhandler.UserController,
) *UserRoutes {

	routes := &UserRoutes{
		Gin:            gin,
		AuthMiddleware: AuthMiddleware,
		userController: userController,
	}

	routes.InitUserRoutes()

	return routes
}

func (userRoutes *UserRoutes) InitUserRoutes() {
	app := userRoutes.Gin
	appLogado := app.Group("/logado")
	appLogado.Use(userRoutes.AuthMiddleware.AuthMiddlewareLogin())
	appLogado.POST("/user/list", userRoutes.userController.ListUser)
	appLogado.POST("/user/updated/:id", userRoutes.userController.UpdateUser)
	appLogado.POST("/user/created", userRoutes.userController.CreateUser)
	appLogado.GET("/user/get/:id", userRoutes.userController.GetUser)
}
