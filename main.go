package main

import (
	"fmt"
	"log"

	"ArthaFreestyle/Init/config"
	"ArthaFreestyle/Init/database"
	_ "ArthaFreestyle/Init/docs"
	"ArthaFreestyle/Init/internal/controller"
	"ArthaFreestyle/Init/internal/repository"
	"ArthaFreestyle/Init/internal/service"
	"ArthaFreestyle/Init/routes"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/swagger"
)

// @title           TAMPAR API
// @version         1.6
// @description     Tabungan Amankan Pengeluaran Liar - Behavioral Finance API
// @host            localhost:3000
// @BasePath        /

func main() {
	// Load config
	cfg := config.LoadConfig()

	// Connect to database
	db := database.NewConnection(cfg)
	defer db.Close()

	// Repositories
	userRepo := repository.NewUserRepository(db)
	investmentRepo := repository.NewInvestmentRepository(db)
	txRepo := repository.NewTransactionRepository(db)

	// Services
	simulationSvc := service.NewSimulationService()
	geminiSvc := service.NewGeminiService(cfg)
	userSvc := service.NewUserService(userRepo, investmentRepo)
	txSvc := service.NewTransactionService(txRepo, userRepo, investmentRepo, geminiSvc, simulationSvc)

	// Controllers
	userCtrl := controller.NewUserController(userSvc)
	txCtrl := controller.NewTransactionController(txSvc)

	// Fiber
	app := fiber.New(fiber.Config{
		AppName:   "TAMPAR API v1.6",
		BodyLimit: 10 * 1024 * 1024, // 10MB for OCR images
	})

	app.Use(logger.New())
	app.Use(recover.New())
	app.Use(cors.New())

	// Health check
	app.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"app":     "TAMPAR - Tabungan Amankan Pengeluaran Liar",
			"version": "1.6",
			"status":  "🔥 Siap nge-roast pengeluaran kamu!",
		})
	})

	// Swagger
	app.Get("/swagger/*", swagger.HandlerDefault)

	// Routes
	routes.Setup(app, userCtrl, txCtrl)

	// Start
	port := fmt.Sprintf(":%s", cfg.AppPort)
	log.Printf("🚀 TAMPAR API v1.6 running on port %s", cfg.AppPort)
	log.Fatal(app.Listen(port))
}
