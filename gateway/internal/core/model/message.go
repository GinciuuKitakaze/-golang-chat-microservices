package core_model

import (
	"time"
	"uuid"
)

// Message — сообщение внутри Gateway.
type Message struct {
	ID        uuid.UUID
	ChatID    uuid.UUID
	SenderID  uuid.UUID
	Text      string
	CreatedAt time.Time
}
