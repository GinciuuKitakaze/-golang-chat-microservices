package dto

import "uuid"

// UserRequest — данные для создания пользователя.
type UserRequest struct {
	Name  string  `json:"name" validate:"required,min=3,max=100"`
	Email *string `json:"email" validate:"required_without=Phone,omitempty,email,max=100"`
	Phone *string `json:"phone" validate:"required_without=Email,omitempty,min=10,max=20,startswith=+"`
}

// UserResponse — пользователь в HTTP-ответе.
type UserResponse struct {
	ID    uuid.UUID `json:"id"`
	Name  string    `json:"name"`
	Email *string   `json:"email"`
	Phone *string   `json:"phone"`
}

// UpdateUserRequest — изменяемые данные пользователя.
// ID пользователя передаётся отдельно через path.
type UpdateUserRequest struct {
	Name  string  `json:"name" validate:"required,min=3,max=100"`
	Email *string `json:"email" validate:"required_without=Phone,omitempty,email,max=100"`
	Phone *string `json:"phone" validate:"required_without=Email,omitempty,min=10,max=20,startswith=+"`
}
