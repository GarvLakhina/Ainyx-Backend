package models

// CreateUserRequest is the expected JSON body for POST /users.
// `validate` tags are read by go-playground/validator.
type CreateUserRequest struct {
	Name string `json:"name" validate:"required,min=1"`
	Dob  string `json:"dob"  validate:"required"`  // expected format: YYYY-MM-DD
}

// UpdateUserRequest is the expected JSON body for PUT /users/:id.
type UpdateUserRequest struct {
	Name string `json:"name" validate:"required,min=1"`
	Dob  string `json:"dob"  validate:"required"`
}

// UserResponse is returned for POST and PUT — no age field.
type UserResponse struct {
	ID   int32  `json:"id"`
	Name string `json:"name"`
	Dob  string `json:"dob"`  // formatted as YYYY-MM-DD
}

// UserWithAgeResponse is returned for GET endpoints — includes calculated age.
type UserWithAgeResponse struct {
	ID   int32  `json:"id"`
	Name string `json:"name"`
	Dob  string `json:"dob"`
	Age  int    `json:"age"`
}

// PaginatedUsersResponse wraps the list with pagination metadata.
type PaginatedUsersResponse struct {
	Data       []UserWithAgeResponse `json:"data"`
	Page       int                   `json:"page"`
	Limit      int                   `json:"limit"`
	Total      int64                 `json:"total"`
	TotalPages int64                 `json:"total_pages"`
}

// ErrorResponse is the standard error shape returned on failures.
type ErrorResponse struct {
	Error string `json:"error"`
}
