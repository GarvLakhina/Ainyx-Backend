package main

import (
	"database/sql"
	"fmt"
	"log"

	"github.com/gofiber/fiber/v2"
	_ "github.com/jackc/pgx/v5/stdlib" // registers "pgx" driver for database/sql

	"github.com/garv/ainyx-backend/config"
	db "github.com/garv/ainyx-backend/db/sqlc"
	"github.com/garv/ainyx-backend/internal/handler"
	"github.com/garv/ainyx-backend/internal/logger"
	"github.com/garv/ainyx-backend/internal/repository"
	"github.com/garv/ainyx-backend/internal/routes"
	"github.com/garv/ainyx-backend/internal/service"
)

func main() {
	// 1. Initialize structured logger (Uber Zap)
	if err := logger.Init(); err != nil {
		log.Fatalf("failed to init logger: %v", err)
	}
	defer logger.Sync() // flush any buffered log entries on exit

	// 2. Load config from .env / environment variables
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	// 3. Connect to PostgreSQL using the pgx stdlib driver
	sqlDB, err := sql.Open("pgx", cfg.DSN())
	if err != nil {
		log.Fatalf("failed to open db: %v", err)
	}
	defer sqlDB.Close()

	// Verify the connection is actually alive
	if err := sqlDB.Ping(); err != nil {
		log.Fatalf("failed to ping db: %v", err)
	}

	// 4. Wire up dependency chain: DB → SQLC Queries → Repository → Service → Handler
	queries := db.New(sqlDB)
	repo := repository.New(queries)
	svc := service.New(repo)
	h := handler.New(svc)

	// 5. Create Fiber app and register routes + middleware
	app := fiber.New(fiber.Config{
		// Custom error handler so all errors return JSON (not plain text)
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			var e *fiber.Error
			if ferr, ok := err.(*fiber.Error); ok {
				code = ferr.Code
				e = ferr
			} else {
				e = fiber.NewError(code, err.Error())
			}
			return c.Status(code).JSON(fiber.Map{"error": e.Message})
		},
	})

	routes.Register(app, h)

	// 6. Start the server
	addr := fmt.Sprintf(":%s", cfg.ServerPort)
	log.Printf("server starting on %s", addr)
	if err := app.Listen(addr); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
