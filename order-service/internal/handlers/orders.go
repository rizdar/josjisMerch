package handlers

import (
	"github.com/gofiber/fiber/v2"
)

// GetOrders returns a list of all orders (stub).
func GetOrders(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"message": "Get all orders",
		"orders":  []interface{}{},
	})
}

// GetOrder returns a single order by ID (stub).
func GetOrder(c *fiber.Ctx) error {
	id := c.Params("id")
	return c.JSON(fiber.Map{
		"message": "Get order",
		"id":      id,
	})
}

// CreateOrder creates a new order (stub).
func CreateOrder(c *fiber.Ctx) error {
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Order created",
	})
}

// UpdateOrderStatus updates the status of an existing order (stub).
func UpdateOrderStatus(c *fiber.Ctx) error {
	id := c.Params("id")
	return c.JSON(fiber.Map{
		"message": "Order status updated",
		"id":      id,
	})
}
