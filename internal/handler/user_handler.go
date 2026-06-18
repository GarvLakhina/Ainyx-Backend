package handler

import (
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"

	"github.com/garv/ainyx-backend/internal/logger"
	"github.com/garv/ainyx-backend/internal/models"
	"github.com/garv/ainyx-backend/internal/service"
)

// UserHandler holds dependencies needed to serve HTTP requests.
type UserHandler struct {
	svc      *service.UserService
	validate *validator.Validate
}

// New creates a UserHandler. We inject the service so it's easy to swap in tests.
func New(svc *service.UserService) *UserHandler {
	return &UserHandler{
		svc:      svc,
		validate: validator.New(),
	}
}

// parseID extracts the ":id" route param and converts it to int32.
// Returns an error response directly if it's invalid.
func (h *UserHandler) parseID(c *fiber.Ctx) (int32, error) {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil || id < 1 {
		return 0, c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{Error: "invalid id"})
	}
	return int32(id), nil
}

// CreateUser handles POST /users
func (h *UserHandler) CreateUser(c *fiber.Ctx) error {
	var req models.CreateUserRequest

	// BodyParser decodes the JSON body into our struct
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{Error: "invalid request body"})
	}

	// validator checks `validate` struct tags (required, min=1, etc.)
	if err := h.validate.Struct(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{Error: err.Error()})
	}

	user, err := h.svc.CreateUser(c.Context(), req)
	if err != nil {
		logger.Log.Error("CreateUser failed", zap.Error(err))
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{Error: err.Error()})
	}

	logger.Log.Info("user created", zap.Int32("id", user.ID), zap.String("name", user.Name))
	return c.Status(fiber.StatusCreated).JSON(user)
}

// GetUser handles GET /users/:id
func (h *UserHandler) GetUser(c *fiber.Ctx) error {
	id, err := h.parseID(c)
	if err != nil {
		return err
	}

	user, err := h.svc.GetUser(c.Context(), id)
	if err != nil {
		if err.Error() == "user not found" {
			return c.Status(fiber.StatusNotFound).JSON(models.ErrorResponse{Error: "user not found"})
		}
		logger.Log.Error("GetUser failed", zap.Error(err), zap.Int32("id", id))
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{Error: err.Error()})
	}

	logger.Log.Info("user fetched", zap.Int32("id", id))
	return c.JSON(user)
}

// UpdateUser handles PUT /users/:id
func (h *UserHandler) UpdateUser(c *fiber.Ctx) error {
	id, err := h.parseID(c)
	if err != nil {
		return err
	}

	var req models.UpdateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{Error: "invalid request body"})
	}
	if err := h.validate.Struct(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{Error: err.Error()})
	}

	user, err := h.svc.UpdateUser(c.Context(), id, req)
	if err != nil {
		if err.Error() == "user not found" {
			return c.Status(fiber.StatusNotFound).JSON(models.ErrorResponse{Error: "user not found"})
		}
		logger.Log.Error("UpdateUser failed", zap.Error(err), zap.Int32("id", id))
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{Error: err.Error()})
	}

	logger.Log.Info("user updated", zap.Int32("id", id))
	return c.JSON(user)
}

// DeleteUser handles DELETE /users/:id
func (h *UserHandler) DeleteUser(c *fiber.Ctx) error {
	id, err := h.parseID(c)
	if err != nil {
		return err
	}

	if err := h.svc.DeleteUser(c.Context(), id); err != nil {
		logger.Log.Error("DeleteUser failed", zap.Error(err), zap.Int32("id", id))
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{Error: err.Error()})
	}

	logger.Log.Info("user deleted", zap.Int32("id", id))
	// 204 No Content — no response body
	return c.SendStatus(fiber.StatusNoContent)
}

// ListUsers handles GET /users with optional ?page=1&limit=10
func (h *UserHandler) ListUsers(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))

	result, err := h.svc.ListUsers(c.Context(), page, limit)
	if err != nil {
		logger.Log.Error("ListUsers failed", zap.Error(err))
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{Error: err.Error()})
	}

	logger.Log.Info("users listed", zap.Int64("total", result.Total), zap.Int("page", page))
	return c.JSON(result)
}
