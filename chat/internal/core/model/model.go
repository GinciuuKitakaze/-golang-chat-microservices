package core_model

import (
	"time"
	"uuid"
)

// ChatType представляет тип чата.
type ChatType string

const (
	ChatTypeDirect ChatType = "direct" // личный
	ChatTypeGroup  ChatType = "group"  // групповой
)

type CreateChat struct {
	CreatorID uuid.UUID
	TargetID  uuid.UUID
}
type Chat struct {
	ID        uuid.UUID
	Type      ChatType
	CreatedAt time.Time
}

type ChatMember struct {
	ChatID   uuid.UUID
	UserID   uuid.UUID
	JoinedAt time.Time
}

type CreateMessage struct {
	ChatID   uuid.UUID
	SenderID uuid.UUID
	Text     string
}

type Message struct {
	ID        uuid.UUID
	ChatID    uuid.UUID
	SenderID  uuid.UUID
	Text      string
	CreatedAt time.Time
}
