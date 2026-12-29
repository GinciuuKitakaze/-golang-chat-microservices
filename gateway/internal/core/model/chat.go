package core_model

import (
	"time"
	"uuid"
)

// CreateChat — создание чата внутри Gateway.
type CreateChat struct {
	CreatorID uuid.UUID
	TargetID  uuid.UUID
}

// Chat — чат внутри Gateway.
type Chat struct {
	ID        uuid.UUID
	Type      string
	CreatedAt time.Time
}
