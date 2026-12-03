package routes

import (
	financialchathandler "github.com/Isaacmaterr/crm-golang/internal/handlers/financial_chat_handler"
	"github.com/Isaacmaterr/crm-golang/internal/middlewares"
	"github.com/gin-gonic/gin"
)

type FinancialChatRoutes struct {
	Gin                     *gin.Engine
	AuthMiddleware          *middlewares.AuthMiddleware
	FinancialChatController *financialchathandler.FinancialChatController
}

func NewFinancialChatRoutes(
	g *gin.Engine,
	auth *middlewares.AuthMiddleware,
	controller *financialchathandler.FinancialChatController,
) *FinancialChatRoutes {
	r := &FinancialChatRoutes{
		Gin:                     g,
		AuthMiddleware:          auth,
		FinancialChatController: controller,
	}
	r.InitFinancialChatRoutes()
	return r
}

func (r *FinancialChatRoutes) InitFinancialChatRoutes() {
	logado := r.Gin.Group("/logado")
	logado.Use(r.AuthMiddleware.AuthMiddlewareLogin())
	logado.POST("/financial-chat/api-key", r.FinancialChatController.SaveAPIKey)
	logado.POST("/financial-chat/chat", r.FinancialChatController.Chat)
}
