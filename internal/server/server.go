package server

import (
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	"gorm.io/gorm"

	"net/http"

	"ecommerce/internal/config"
	"ecommerce/internal/services"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

type Server struct {
	config         *config.Config
	db             *gorm.DB
	logger         *zerolog.Logger
	authService    *services.AuthService
	productService *services.ProductService
	userService    *services.UserService
	cartService    *services.CartService
	orderService   *services.OrderService
	uploadService  *services.UploadService
}

func New(cfg *config.Config, db *gorm.DB, logger *zerolog.Logger, authService *services.AuthService, productService *services.ProductService, userService *services.UserService, cartService *services.CartService, orderService *services.OrderService, uploadService *services.UploadService) *Server {
	return &Server{
		config:         cfg,
		db:             db,
		logger:         logger,
		authService:    authService,
		productService: productService,
		userService:    userService,
		cartService:    cartService,
		orderService:   orderService,
		uploadService:  uploadService,
	}
}

func (s *Server) SetupRoutes() *gin.Engine {
	router := gin.New()

	// Middleware
	router.Use(gin.Logger())
	router.Use(gin.Recovery())
	router.Use(s.corsMiddleware())

	// Swagger UI (OpenAPI from `make docs-generate` → package ecommerce/docs)
	router.GET("/docs/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	router.GET("/docs", func(c *gin.Context) {
		c.Redirect(http.StatusFound, "/docs/index.html")
	})
	router.GET("/api-docs", func(c *gin.Context) {
		c.Redirect(http.StatusFound, "/docs/index.html")
	})
	router.GET("/", func(c *gin.Context) {
		c.Redirect(http.StatusFound, "/docs/index.html")
	})
	router.StaticFile("/api/docs", "./docs/rapidoc.html")

	// Routes
	router.GET("/health", s.healthCheck)
	router.Static("/uploads", s.config.Upload.Path)

	api := router.Group("/api/v1")
	{
		auth := api.Group("/auth")
		{ //nolint:gocritic
			auth.POST("/register", s.register)
			auth.POST("/login", s.login)
			auth.POST("/refresh-token", s.refreshToken)
			auth.POST("/logout", s.logout)
		}

		api.GET("/products", s.listProducts)
		api.GET("/products/:id", s.getProduct)
		api.GET("/categories", s.getCategories)

		protected := api.Group("/")
		protected.Use(s.authMiddleware())
		{ //nolint:gocritic
			users := protected.Group("/users")
			{ //nolint:gocritic
				userRoutes := users
				userRoutes.GET("/profile", s.getProfile)
				userRoutes.PUT("/profile", s.updateProfile)
			}

			protected.GET("/cart", s.getCart)
			protected.POST("/cart/items", s.addToCart)
			protected.PUT("/cart/items/:id", s.updateCartItem)

			protected.POST("/orders", s.createOrder)
			protected.GET("/orders", s.listOrders)
			protected.GET("/orders/:id", s.getOrder)

			admin := protected.Group("/")
			admin.Use(s.adminMiddleware())
			{ //nolint:gocritic
				admin.POST("/products", s.createProduct)
				admin.PUT("/products/:id", s.updateProduct)
				admin.DELETE("/products/:id", s.deleteProduct)
				admin.POST("/categories", s.createCategory)
				admin.PUT("/categories/:id", s.updateCategory)
				admin.DELETE("/categories/:id", s.deleteCategory)
				admin.POST("/products/:id/images", s.uploadProductImage)
				admin.PUT("/orders/:id/status", s.updateOrderStatus)
			}
		}

	}

	return router
}

// healthCheck godoc
// @Summary Health check
// @Description Liveness probe for load balancers and orchestrators.
// @Tags Health
// @Produce json
// @Success 200 {object} healthResponseDoc
// @Router /health [get]
func (s *Server) healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (s *Server) corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}
