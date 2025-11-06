package main

import (
	"fmt"
	"log"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/logger"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/nasriadzlani/medmon-be-svc/config"
	"github.com/nasriadzlani/medmon-be-svc/internal/analytics"
	"github.com/nasriadzlani/medmon-be-svc/internal/auth"
	"github.com/nasriadzlani/medmon-be-svc/internal/client"
	"github.com/nasriadzlani/medmon-be-svc/internal/elastic"
	"github.com/nasriadzlani/medmon-be-svc/internal/middleware"
	"github.com/nasriadzlani/medmon-be-svc/internal/user"
	appLogger "github.com/nasriadzlani/medmon-be-svc/pkg/logger"
)

func main() {
	// Load configuration
	cfg := config.LoadConfig()

	// Initialize logger
	if err := appLogger.InitLogger(cfg.Server.Env); err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}
	defer appLogger.Sync()

	// Initialize database
	db, err := initDB(cfg)
	if err != nil {
		appLogger.Log.Fatal(fmt.Sprintf("Failed to connect to database: %v", err))
	}

	// Initialize Elasticsearch
	esClient, err := elastic.NewClient(cfg)
	if err != nil {
		appLogger.Log.Fatal(fmt.Sprintf("Failed to connect to Elasticsearch: %v", err))
	}

	// Initialize repositories
	userRepo := user.NewRepository(db)
	clientRepo := client.NewRepository(db)

	// Initialize services
	userService := user.NewService(userRepo)
	clientService := client.NewService(clientRepo)
	elasticService := elastic.NewService(esClient)

	// Initialize handlers
	authHandler := auth.NewHandler(userService, userRepo, cfg)
	userHandler := user.NewHandler(userService)
	clientHandler := client.NewHandler(clientService)
	analyticsHandler := analytics.NewHandler(elasticService)

	// Initialize Fiber app
	app := fiber.New(fiber.Config{
		ErrorHandler: customErrorHandler,
	})

	// Middleware
	app.Use(recover.New())
	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{"GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS"},
		AllowHeaders: []string{"Origin", "Content-Type", "Accept", "Authorization"},
	}))

	// Routes
	setupRoutes(app, cfg, authHandler, userHandler, clientHandler, analyticsHandler)

	// Start server
	addr := fmt.Sprintf("%s:%s", cfg.Server.Host, cfg.Server.Port)
	appLogger.Log.Info(fmt.Sprintf("Server starting on %s", addr))
	if err := app.Listen(addr); err != nil {
		appLogger.Log.Fatal(fmt.Sprintf("Failed to start server: %v", err))
	}
}

func initDB(cfg *config.Config) (*gorm.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.User,
		cfg.Database.Password,
		cfg.Database.Name,
		cfg.Database.SSLMode,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	// // Auto migrate
	// if err := db.AutoMigrate(&user.User{}, &client.Client{}); err != nil {
	// 	return nil, err
	// }

	return db, nil
}

func setupRoutes(
	app *fiber.App,
	cfg *config.Config,
	authHandler *auth.Handler,
	userHandler *user.Handler,
	clientHandler *client.Handler,
	analyticsHandler *analytics.Handler,
) {
	// Health check
	app.Get("/health", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status": "ok",
		})
	})

	// API Documentation
	app.Get("/docs", func(c fiber.Ctx) error {
		return c.SendFile("./docs/index.html")
	})
	app.Get("/docs/openapi.yaml", func(c fiber.Ctx) error {
		return c.SendFile("./docs/openapi.yaml")
	})

	api := app.Group("/api")

	// Auth routes (public)
	authRoutes := api.Group("/auth")
	authRoutes.Post("/login", authHandler.Login)
	authRoutes.Post("/register", authHandler.Register) // Only for superadmin

	// Protected routes
	protected := api.Group("", middleware.AuthMiddleware(cfg))

	// User routes (superadmin only)
	userRoutes := protected.Group("/users", middleware.RoleMiddleware(user.RoleSuperAdmin))
	userRoutes.Get("/", userHandler.GetAllUsers)
	userRoutes.Get("/:id", userHandler.GetUser)
	userRoutes.Put("/:id", userHandler.UpdateUser)
	userRoutes.Delete("/:id", userHandler.DeleteUser)

	// Client routes (superadmin only)
	clientRoutes := protected.Group("/clients", middleware.RoleMiddleware(user.RoleSuperAdmin))
	clientRoutes.Post("/", clientHandler.CreateClient)
	clientRoutes.Get("/", clientHandler.GetAllClients)
	clientRoutes.Get("/:id", clientHandler.GetClient)
	clientRoutes.Put("/:id", clientHandler.UpdateClient)
	clientRoutes.Delete("/:id", clientHandler.DeleteClient)

	// Analytics routes (authenticated users)
	analyticsRoutes := protected.Group("/analytics")
	analyticsRoutes.Get("/trend", analyticsHandler.GetTrend)
	analyticsRoutes.Get("/sentiment", analyticsHandler.GetSentiment)
	analyticsRoutes.Get("/media", analyticsHandler.GetTopMedia)

	// Search route (authenticated users)
	protected.Get("/search", analyticsHandler.Search)
}

func customErrorHandler(c fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	message := "Internal Server Error"

	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
		message = e.Message
	}

	return c.Status(code).JSON(fiber.Map{
		"error": message,
	})
}
