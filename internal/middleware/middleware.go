package middleware

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/garv/ainyx-backend/internal/logger"
)

// RequestID injects a unique X-Request-ID header into every response.
// If the client sends one, we reuse it; otherwise we generate a new UUID.
// This lets you trace a single request across logs.
func RequestID() fiber.Handler {
	return func(c *fiber.Ctx) error {
		requestID := c.Get("X-Request-ID")
		if requestID == "" {
			requestID = uuid.New().String()
		}
		// Set it on the response so the caller can reference it
		c.Set("X-Request-ID", requestID)
		// Store in locals so handlers can log it if needed
		c.Locals("requestID", requestID)
		return c.Next()
	}
}

// Logger logs the HTTP method, path, status code, and duration for every request.
// It runs AFTER the handler (via c.Next()) so it knows the final status.
func Logger() fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()

		// Let the next handler run
		err := c.Next()

		duration := time.Since(start)
		requestID, _ := c.Locals("requestID").(string)

		logger.Log.Info("request",
			zap.String("method", c.Method()),
			zap.String("path", c.Path()),
			zap.Int("status", c.Response().StatusCode()),
			zap.Duration("duration", duration),
			zap.String("request_id", requestID),
		)

		return err
	}
}
