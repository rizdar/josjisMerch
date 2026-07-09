package routes

import (
	"github.com/gofiber/fiber/v2"
	"kain/order-service/internal/handlers"
)

// Setup registers all routes for the order-service.
func Setup(app *fiber.App) {
	api := app.Group("/api/v1")

	orders := api.Group("/orders")
	orders.Get("/", handlers.GetOrders)
	orders.Get("/:id", handlers.GetOrder)
	orders.Post("/", handlers.CreateOrder)
	orders.Patch("/:id/status", handlers.UpdateOrderStatus)
}
