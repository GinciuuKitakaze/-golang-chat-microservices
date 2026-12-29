package dto

import (
	"time"
	"uuid"
)

// MessageRequest — данные для создания сообщения.
type MessageRequest struct {
	Text string `json:"text" validate:"required,max=100"`
}

// MessageResponse — сообщение в HTTP-ответе.
type MessageResponse struct {
	ID        uuid.UUID `json:"id"`
	ChatID    uuid.UUID `json:"chat_id"`
	SenderID  uuid.UUID `json:"sender_id"`
	Text      string    `json:"text"`
	CreatedAt time.Time `json:"created_at"`
}
