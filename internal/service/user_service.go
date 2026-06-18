package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	db "github.com/garv/ainyx-backend/db/sqlc"
	"github.com/garv/ainyx-backend/internal/models"
	"github.com/garv/ainyx-backend/internal/repository"
)

// UserService contains all business logic for the users domain.
type UserService struct {
	repo *repository.UserRepository
}

func New(repo *repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

// CalculateAge computes how many full years have elapsed since dob.
// Logic: start with (currentYear - dobYear), then subtract 1 if the
// birthday hasn't occurred yet this calendar year.
func CalculateAge(dob time.Time) int {
	now := time.Now()
	age := now.Year() - dob.Year()

	// Has the birthday passed yet this year?
	// If today is before the month/day of birth, subtract one year.
	birthdayThisYear := time.Date(now.Year(), dob.Month(), dob.Day(), 0, 0, 0, 0, now.Location())
	if now.Before(birthdayThisYear) {
		age--
	}
	return age
}

// parseDob converts a "YYYY-MM-DD" string into a time.Time.
func parseDob(dobStr string) (time.Time, error) {
	t, err := time.Parse("2006-01-02", dobStr)
	if err != nil {
		return time.Time{}, fmt.Errorf("dob must be in YYYY-MM-DD format")
	}
	if t.After(time.Now()) {
		return time.Time{}, fmt.Errorf("dob cannot be in the future")
	}
	return t, nil
}

// toUserResponse converts a DB User to the create/update response (no age).
func toUserResponse(u db.User) models.UserResponse {
	return models.UserResponse{
		ID:   u.ID,
		Name: u.Name,
		Dob:  u.Dob.Format("2006-01-02"),
	}
}

// toUserWithAge converts a DB User to the get/list response (with age).
func toUserWithAge(u db.User) models.UserWithAgeResponse {
	return models.UserWithAgeResponse{
		ID:   u.ID,
		Name: u.Name,
		Dob:  u.Dob.Format("2006-01-02"),
		Age:  CalculateAge(u.Dob),
	}
}

// CreateUser validates input, writes to DB, returns response.
func (s *UserService) CreateUser(ctx context.Context, req models.CreateUserRequest) (models.UserResponse, error) {
	dob, err := parseDob(req.Dob)
	if err != nil {
		return models.UserResponse{}, err
	}

	user, err := s.repo.Create(ctx, db.CreateUserParams{
		Name: req.Name,
		Dob:  dob,
	})
	if err != nil {
		return models.UserResponse{}, fmt.Errorf("failed to create user: %w", err)
	}

	return toUserResponse(user), nil
}

// GetUser fetches a single user by ID. Returns a specific error if not found.
func (s *UserService) GetUser(ctx context.Context, id int32) (models.UserWithAgeResponse, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.UserWithAgeResponse{}, fmt.Errorf("user not found")
		}
		return models.UserWithAgeResponse{}, fmt.Errorf("failed to get user: %w", err)
	}
	return toUserWithAge(user), nil
}

// UpdateUser validates and updates a user record.
func (s *UserService) UpdateUser(ctx context.Context, id int32, req models.UpdateUserRequest) (models.UserResponse, error) {
	dob, err := parseDob(req.Dob)
	if err != nil {
		return models.UserResponse{}, err
	}

	user, err := s.repo.Update(ctx, db.UpdateUserParams{
		ID:   id,
		Name: req.Name,
		Dob:  dob,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.UserResponse{}, fmt.Errorf("user not found")
		}
		return models.UserResponse{}, fmt.Errorf("failed to update user: %w", err)
	}

	return toUserResponse(user), nil
}

// DeleteUser removes a user by ID.
func (s *UserService) DeleteUser(ctx context.Context, id int32) error {
	return s.repo.Delete(ctx, id)
}

// ListUsers returns a paginated list of users with age.
func (s *UserService) ListUsers(ctx context.Context, page, limit int) (models.PaginatedUsersResponse, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	offset := (page - 1) * limit

	users, err := s.repo.List(ctx, db.ListUsersParams{
		Limit:  int32(limit),
		Offset: int32(offset),
	})
	if err != nil {
		return models.PaginatedUsersResponse{}, fmt.Errorf("failed to list users: %w", err)
	}

	total, err := s.repo.Count(ctx)
	if err != nil {
		return models.PaginatedUsersResponse{}, fmt.Errorf("failed to count users: %w", err)
	}

	data := make([]models.UserWithAgeResponse, 0, len(users))
	for _, u := range users {
		data = append(data, toUserWithAge(u))
	}

	totalPages := total / int64(limit)
	if total%int64(limit) != 0 {
		totalPages++
	}

	return models.PaginatedUsersResponse{
		Data:       data,
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
	}, nil
}
