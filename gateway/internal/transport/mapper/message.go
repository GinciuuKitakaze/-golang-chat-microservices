package transport_mapper

import (
	"uuid"

	core_model "github.com/GinciuuKitakaze/gateway/internal/core/model"
	"github.com/GinciuuKitakaze/gateway/internal/transport/dto"
)

// ToDomainMessage — преобразует DTO сообщения
// во внутреннюю модель Gateway.
func ToDomainMessage(
	message dto.MessageRequest,
	chatID uuid.UUID,
	senderID uuid.UUID,
) core_model.Message {
	return core_model.Message{
		ChatID:   chatID,
		SenderID: senderID,
		Text:     message.Text,
	}
}

// ToDTOMessage — преобразует внутреннюю модель сообщения
// в HTTP DTO ответа.
func ToDTOMessage(
	message core_model.Message,
) dto.MessageResponse {
	return dto.MessageResponse{
		ID:        message.ID,
		ChatID:    message.ChatID,
		SenderID:  message.SenderID,
		Text:      message.Text,
		CreatedAt: message.CreatedAt,
	}
}

// ToDTOMessages — преобразует список сообщений
// в список HTTP DTO.
func ToDTOMessages(
	messages []core_model.Message,
) []dto.MessageResponse {
	res := make([]dto.MessageResponse, len(messages))

	for i, message := range messages {
		res[i] = ToDTOMessage(message)
	}

	return res
}
