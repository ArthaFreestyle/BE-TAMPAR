package routes

import (
	"ArthaFreestyle/Init/internal/controller"

	"github.com/gofiber/fiber/v2"
)

func Setup(app *fiber.App,
	userCtrl *controller.UserController,
	txCtrl *controller.TransactionController,
) {
	v1 := app.Group("/api/v1")

	// Users
	users := v1.Group("/users")
	users.Post("/profile", userCtrl.UpsertProfile)
	users.Get("/profile", userCtrl.GetProfile)

	// Transactions
	tx := v1.Group("/transactions")
	tx.Post("/manual", txCtrl.ManualInput)
	tx.Post("/ocr", txCtrl.OCRInput)
	tx.Put("/:id/resolve", txCtrl.Resolve)
}
