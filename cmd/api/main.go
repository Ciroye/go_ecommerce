package main

import (
	"os"
	"os/signal"
	"syscall"

	"github.com/gin-gonic/gin"

	_ "ecommerce/docs" // register swag spec for gin-swagger /docs/doc.json
	"ecommerce/internal/config"
	"ecommerce/internal/database"
	"ecommerce/internal/interfaces"
	"ecommerce/internal/logger"
	"ecommerce/internal/provider"
	"ecommerce/internal/server"
	"ecommerce/internal/services"

	"net/http"
	"time"

	"context"
)

// @title E-Commerce API
// @version 1.0
// @description REST API for the e-commerce service. Versioned routes live under /api/v1.
// @contact.name API Support
// @contact.email support@example.com
// @host localhost:8080
// @BasePath /
// @schemes http
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Bearer token for authentication
// @type http
// @scheme bearer

func main() {
	log := logger.New()
	cfg, err := config.Load()
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to load config")
	}

	db, err := database.New(&cfg.Database)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to connect to database")
	}

	mainDb, err := db.DB()
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to get main database")
	}
	defer mainDb.Close()

	gin.SetMode(cfg.Server.GinMode)

	authService := services.NewAuthService(db, cfg)
	productService := services.NewProductService(db)
	userService := services.NewUserService(db)
	var uploadProvider interfaces.UploadProvider
	switch cfg.Upload.UploadProvider {
	case "local":
		uploadProvider = provider.NewLocalUploadProvider(cfg.Upload.Path)
	case "s3":
		uploadProvider = provider.NewS3UploadProvider(cfg)
	}
	uploadService := services.NewUploadService(uploadProvider)
	cartService := services.NewCartService(db)
	orderService := services.NewOrderService(db)

	srv := server.New(cfg, db, &log, authService, productService, userService, cartService, orderService, uploadService)
	router := srv.SetupRoutes()

	httpServer := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	go func() {
		log.Info().Msg("Starting server")
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("Failed to start server")
		}
		log.Info().Msg("Server started")
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Info().Msg("Shutting down server")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(ctx); err != nil {
		log.Error().Err(err).Msg("Failed to shutdown server")
		return
	}
	log.Info().Msg("Server shutdown")

}
