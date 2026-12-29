package repository_model

import (
	"time"
	"uuid"
)

type Chat struct {
	ID        uuid.UUID
	Type      string
	CreatedAt time.Time
}

type ChatMember struct {
	ChatID   uuid.UUID
	UserID   uuid.UUID
	JoinedAt time.Time
}

type Message struct {
	ID        uuid.UUID
	ChatID    uuid.UUID
	SenderID  uuid.UUID
	Text      string
	CreatedAt time.Time
}
