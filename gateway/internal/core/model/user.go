package core_model

import "uuid"

// User — пользователь внутри Gateway.
type User struct {
	ID    uuid.UUID
	Name  string
	Email *string
	Phone *string
}

// UpdateUser — данные для обновления пользователя.
type UpdateUser struct {
	ID    uuid.UUID
	Name  string
	Email *string
	Phone *string
}
