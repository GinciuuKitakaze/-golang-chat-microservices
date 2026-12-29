package transport_mapper

import (
	"uuid"

	core_model "github.com/GinciuuKitakaze/gateway/internal/core/model"
	"github.com/GinciuuKitakaze/gateway/internal/transport/dto"
)

// ToDomainCreateChat — преобразует HTTP DTO создания чата
// во внутреннюю модель Gateway.
func ToDomainCreateChat(
	chat dto.ChatRequest,
	creatorID uuid.UUID,
) core_model.CreateChat {
	return core_model.CreateChat{
		CreatorID: creatorID,
		TargetID:  chat.TargetID,
	}
}

// ToDTOChat — преобразует внутреннюю модель чата
// в HTTP DTO ответа.
func ToDTOChat(
	chat core_model.Chat,
) dto.ChatResponse {
	return dto.ChatResponse{
		ID:        chat.ID,
		Type:      chat.Type,
		CreatedAt: chat.CreatedAt,
	}
}

// ToDTOChats — преобразует список чатов
// в список HTTP DTO.
func ToDTOChats(
	chats []core_model.Chat,
) []dto.ChatResponse {
	res := make([]dto.ChatResponse, len(chats))

	for i, chat := range chats {
		res[i] = ToDTOChat(chat)
	}

	return res
}
