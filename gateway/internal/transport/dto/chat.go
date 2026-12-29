package dto

import (
	"time"
	"uuid"
)

// ChatRequest — данные для создания чата.
type ChatRequest struct {
	TargetID uuid.UUID `json:"target_id" validate:"required,uuid"`
}

// ChatResponse — чат в HTTP-ответе.
type ChatResponse struct {
	ID        uuid.UUID `json:"id"`
	Type      string    `json:"type"`
	CreatedAt time.Time `json:"created_at"`
}
