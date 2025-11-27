package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"github.com/Isaacmaterr/crm-golang/internal/config"
	"github.com/Isaacmaterr/crm-golang/internal/databases"
	userhandler "github.com/Isaacmaterr/crm-golang/internal/handlers/user_handler"
	"github.com/Isaacmaterr/crm-golang/internal/middlewares"
	"github.com/Isaacmaterr/crm-golang/internal/repository"
	"github.com/Isaacmaterr/crm-golang/internal/routes"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"go.uber.org/fx"
)

func NewDevelopmentLogger() (*zap.Logger, error) {
	logPath := "./logs"
	encoderConfig := zap.NewProductionEncoderConfig()
	encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder

	encoderConfig.EncodeLevel = zapcore.CapitalLevelEncoder

	// Configuração para arquivo (JSON)
	fileEncoder := zapcore.NewJSONEncoder(encoderConfig)
	logFile, _, err := zap.Open(logPath)
	if err != nil {
		return nil, err
	}
	fileCore := zapcore.NewCore(fileEncoder, logFile, zapcore.InfoLevel)

	// Configuração para console (texto formatado)
	consoleEncoder := zapcore.NewConsoleEncoder(encoderConfig)
	consoleCore := zapcore.NewCore(consoleEncoder, zapcore.AddSync(os.Stdout), zapcore.DebugLevel)

	// Combina os cores
	core := zapcore.NewTee(fileCore, consoleCore)

	// Cria o logger com caller function
	return zap.New(core, zap.AddCaller()), nil
}

func NewGinApi(lx fx.Lifecycle) *gin.Engine {
	gin.SetMode(gin.DebugMode)
	r := gin.Default()

	// CORS PRIMEIRO
	config := cors.DefaultConfig()
	config.AllowAllOrigins = true
	config.AllowCredentials = true
	config.AllowHeaders = []string{"*"}
	config.AllowMethods = []string{"*"}

	r.Use(cors.New(config))
	return r
}

func NewGinApiStart(
	r *gin.Engine,
	routeVisitor *routes.RouteVisitor,
	routeUser *routes.UserRoutes,
	lx fx.Lifecycle,
	logger *zap.Logger,

) {
	srv := &http.Server{
		Addr:    ":8080",
		Handler: r,
	}
	lx.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			go func() {

				logger.Info("Starting HTTP server")
				err := srv.ListenAndServe()
				if err != nil {

					logger.Info("Falha ao iniciar o servidor:" + err.Error())
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			logger.Info("Shutting down server gracefully")
			shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			return srv.Shutdown(shutdownCtx)
		},
	})
}

func main() {
	appFx := fx.New(
		fx.Provide(
			NewDevelopmentLogger,
		),
		fx.Provide(
			config.NewConfig,
			NewGinApi,
			validator.New,
			databases.NewDatabaseMysql,
			repository.NewUserRepository,
			userhandler.NewUserController,
			middlewares.NewAuthMiddleware,
			routes.NewRouteVisitor,
			routes.NewRouteUser,
		),
		fx.Invoke(NewGinApiStart),
	)

	done := make(chan struct{})

	// Configura o handler de sinais
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		sig := <-sigChan
		log.Printf("Recebido sinal: %v", sig)

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)

		defer cancel()

		if err := appFx.Stop(ctx); err != nil {
			log.Printf("Erro no shutdown: %v", err)
		}

		close(done) // Sinaliza que o shutdown foi concluído
	}()
	if err := appFx.Start(context.Background()); err != nil {
		log.Fatal(err)
	}
	log.Println("teste saida start")
	<-done // Aguarda o shutdown completo antes de sair
	log.Println("Servidor encerrado com sucesso.")
}
