package routes

import (
	"github.com/gofiber/fiber/v2"

	"github.com/garv/ainyx-backend/internal/handler"
	"github.com/garv/ainyx-backend/internal/middleware"
)

// Register wires up all routes and middleware onto the Fiber app.
func Register(app *fiber.App, h *handler.UserHandler) {
	// Apply middleware globally — every request goes through these
	app.Use(middleware.RequestID())
	app.Use(middleware.Logger())

	// Health check — useful for Docker/k8s probes
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	// Group all user endpoints under /users
	users := app.Group("/users")
	users.Post("/", h.CreateUser)
	users.Get("/", h.ListUsers)
	users.Get("/:id", h.GetUser)
	users.Put("/:id", h.UpdateUser)
	users.Delete("/:id", h.DeleteUser)
}
